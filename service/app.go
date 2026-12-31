package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/circodeflow/WeeklyReport/model"
	"gorm.io/gorm"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type App struct {
	connect      shareConnector
	DB           *gorm.DB
	DataDir      string
	Key          []byte
	SecureCookie bool
	ExportMu     sync.Mutex
	ScheduleMu   sync.Mutex
	Wake         chan struct{}
	AuthMu       sync.Mutex
	Attempts     map[string][]time.Time
	ExportWG     sync.WaitGroup
}

func New(db *gorm.DB, dir string) (*App, error) {
	key, err := os.ReadFile(filepath.Join(dir, "secret.key"))
	if os.IsNotExist(err) {
		key = make([]byte, 32)
		if _, err = rand.Read(key); err != nil {
			return nil, err
		}
		f, e := os.OpenFile(filepath.Join(dir, "secret.key"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return nil, e
		}
		_, err = f.Write(key)
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
	}
	if err != nil {
		return nil, err
	}
	if len(key) != 32 {
		return nil, errors.New("secret.key 必须为32字节")
	}
	return &App{connect: connectSMB, Wake: make(chan struct{}, 1), DB: db, DataDir: dir, Key: key, SecureCookie: os.Getenv("COOKIE_SECURE") == "true", Attempts: map[string][]time.Time{}}, nil
}
func (a *App) Audit(uid uint, action, detail string) {
	a.DB.Create(&model.AuditLog{UserID: uid, Action: action, Detail: detail})
}
func (a *App) Encrypt(text string) (string, error) {
	b, err := aes.NewCipher(a.Key)
	if err != nil {
		return "", err
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		return "", err
	}
	n := make([]byte, g.NonceSize())
	if _, err = io.ReadFull(rand.Reader, n); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(g.Seal(n, n, []byte(text), nil)), nil
}
func (a *App) Decrypt(text string) (string, error) {
	if text == "" {
		return "", nil
	}
	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return "", err
	}
	c, err := aes.NewCipher(a.Key)
	if err != nil {
		return "", err
	}
	g, err := cipher.NewGCM(c)
	if err != nil {
		return "", err
	}
	if len(b) < g.NonceSize() {
		return "", errors.New("无效的加密配置")
	}
	out, err := g.Open(nil, b[:g.NonceSize()], b[g.NonceSize():], nil)
	return string(out), err
}

type SMBConfig struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Share       string `json:"share"`
	Domain      string `json:"domain"`
	Username    string `json:"username"`
	Password    string `json:"password,omitempty"`
	Path        string `json:"path"`
	Dialect     string `json:"dialect"`
	HasPassword bool   `json:"has_password"`
}
type Settings struct {
	ReportsVisibleToMembers bool              `json:"reports_visible_to_members"`
	SMB                     SMBConfig         `json:"smb"`
	Templates               map[string]string `json:"templates"`
}

func (a *App) Settings(reveal bool) (Settings, error) {
	s := Settings{SMB: SMBConfig{Port: 445, Path: "WeeklyReport", Dialect: "3.1.1"}, Templates: map[string]string{"folder": "{user}-周报-{start}至{end}", "all_year": "全部人员-{year}.report.xlsx", "users_year": "选中{count}人-{year}.report.xlsx", "all_week": "全部人员-{weekly}.report.xlsx", "users_week": "{user}-{weeky}.report.xlsx", "custom": "周报-{start}-{end}.report.xlsx"}}
	var row model.Setting
	if err := a.DB.First(&row, "key = ?", "system").Error; err == nil {
		if err = json.Unmarshal([]byte(row.Value), &s); err != nil {
			return s, err
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return s, err
	}
	s.SMB.HasPassword = s.SMB.Password != ""
	if reveal {
		p, err := a.Decrypt(s.SMB.Password)
		if err != nil {
			return s, err
		}
		s.SMB.Password = p
	} else {
		s.SMB.Password = ""
	}
	return s, nil
}
func (a *App) SaveSettings(s Settings) error {
	old, err := a.Settings(true)
	if err != nil {
		return err
	}
	if s.SMB.Password == "" {
		s.SMB.Password = old.SMB.Password
	}
	if err = ValidateSettings(s); err != nil {
		return err
	}
	if s.SMB.Password, err = a.Encrypt(s.SMB.Password); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return a.DB.Save(&model.Setting{Key: "system", Value: string(b)}).Error
}
func (a *App) AllowAttempt(ip string) bool {
	a.AuthMu.Lock()
	defer a.AuthMu.Unlock()
	now := time.Now()
	cut := now.Add(-15 * time.Minute)
	if len(a.Attempts) > 10000 {
		for k, ts := range a.Attempts {
			if len(ts) == 0 || ts[len(ts)-1].Before(cut) {
				delete(a.Attempts, k)
			}
		}
	}
	ts := a.Attempts[ip]
	kept := ts[:0]
	for _, t := range ts {
		if t.After(cut) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= 20 {
		a.Attempts[ip] = kept
		return false
	}
	a.Attempts[ip] = append(kept, now)
	return true
}
