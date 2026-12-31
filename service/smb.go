package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/circodeflow/WeeklyReport/common"
	smb "github.com/cloudsoda/go-smb2"
	"io"
	"log/slog"
	"net"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

func ValidateSMB(c SMBConfig) error {
	if c.Port < 1 || c.Port > 65535 {
		return errors.New("SMB端口需在1–65535之间")
	}
	if c.Dialect != "3.0" && c.Dialect != "3.0.2" && c.Dialect != "3.1.1" {
		return errors.New("仅支持SMB 3.0、3.0.2或3.1.1")
	}
	if strings.ContainsAny(c.Share, "/\\") || strings.Contains(c.Path, "\\") || strings.HasPrefix(c.Path, "/") {
		return errors.New("共享名及路径无效，请使用共享下的相对路径")
	}
	for _, s := range strings.Split(c.Path, "/") {
		if s == ".." || s == "." {
			return errors.New("导出路径不能包含上级目录")
		}
	}
	if strings.ContainsRune(c.Path, 0) {
		return errors.New("路径无效")
	}
	return nil
}

type shareConnector func(context.Context, SMBConfig) (remoteShare, error)

type shareFiles interface {
	MkdirAll(string, os.FileMode) error
	Mkdir(string, os.FileMode) error
	OpenFile(string, int, os.FileMode) (io.WriteCloser, error)
	ReadFile(string) ([]byte, error)
	Remove(string) error
	Rename(string, string) error
}

type smbFiles struct{ *smb.Share }

func (s smbFiles) OpenFile(name string, flags int, mode os.FileMode) (io.WriteCloser, error) {
	return s.Share.OpenFile(name, flags, mode)
}

type remoteShare struct {
	Share shareFiles
	Close func()
}

func connectSMB(ctx context.Context, c SMBConfig) (result remoteShare, resultErr error) {
	started := time.Now()
	stage := "validate"
	logger := slog.With("operation", "smb.connect", "host", c.Host, "port", c.Port, "share", c.Share, "path", c.Path, "dialect", c.Dialect)
	defer func() {
		if resultErr != nil {
			logger.Error("SMB连接失败", "stage", stage, "duration", time.Since(started), "error", SMBError(c, resultErr))
		}
	}()
	logger.Debug("开始SMB连接")
	if err := ValidateSMB(c); err != nil {
		return remoteShare{}, err
	}
	if strings.TrimSpace(c.Host) == "" || strings.TrimSpace(c.Share) == "" || strings.TrimSpace(c.Username) == "" {
		return remoteShare{}, errors.New("请先配置SMB服务器、共享名和账号")
	}
	dialect := uint16(0x0311)
	if c.Dialect == "3.0" {
		dialect = 0x0300
	}
	if c.Dialect == "3.0.2" {
		dialect = 0x0302
	}
	d := smb.Dialer{Negotiator: smb.Negotiator{SpecifiedDialect: dialect, RequireMessageSigning: true}, Initiator: &smb.NTLMInitiator{User: c.Username, Password: c.Password, Domain: c.Domain}}
	stage = "tcp_connect"
	address := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
	if err != nil {
		return remoteShare{}, fmt.Errorf("TCP连接失败: %w", err)
	}
	logger.Debug("TCP连接成功", "remote", conn.RemoteAddr().String(), "duration", time.Since(started))
	stage = "negotiate_authenticate"
	session, err := d.DialConn(ctx, conn, address)
	if err != nil {
		conn.Close()
		return remoteShare{}, fmt.Errorf("SMB3协议协商或身份认证失败: %w", err)
	}
	session = session.WithContext(ctx)
	logger.Debug("SMB3协议协商与身份认证成功", "duration", time.Since(started))
	stage = "mount_share"
	share, err := session.Mount(c.Share)
	if err != nil {
		session.Logoff()
		conn.Close()
		return remoteShare{}, fmt.Errorf("无法打开共享: %w", err)
	}
	logger.Debug("打开SMB共享成功", "duration", time.Since(started))
	return remoteShare{smbFiles{share}, func() {
		if err := share.Umount(); err != nil {
			logger.Warn("卸载SMB共享失败", "error", SMBError(c, err))
		}
		if err := session.Logoff(); err != nil {
			logger.Warn("SMB会话注销失败", "error", SMBError(c, err))
		}
		conn.Close()
	}}, nil
}

// SMBError is safe for administrator diagnostics; never expose configured passwords.
func SMBError(c SMBConfig, err error) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	if c.Password != "" {
		message = strings.ReplaceAll(message, c.Password, "[REDACTED]")
	}
	return message
}

func (a *App) TestSMB(c SMBConfig) (resultErr error) {
	started := time.Now()
	stage := "load_settings"
	defer func() {
		attrs := []any{"operation", "smb.test", "stage", stage, "host", c.Host, "port", c.Port, "share", c.Share, "path", c.Path, "duration", time.Since(started)}
		if resultErr != nil {
			message := SMBError(c, resultErr)
			slog.Error("SMB读写测试失败", append(attrs, "error", message)...)
			resultErr = errors.New(message)
		} else {
			slog.Info("SMB读写测试通过", attrs...)
		}
	}()
	old, err := a.Settings(true)
	if err != nil {
		return err
	}
	if c.Password == "" {
		c.Password = old.SMB.Password
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	stage = "connect"
	r, err := a.connect(ctx, c)
	if err != nil {
		return err
	}
	defer r.Close()
	stage = "mkdir"
	slog.Debug("测试SMB目录", "operation", "smb.test", "path", c.Path)
	if c.Path != "" {
		if err = r.Share.MkdirAll(c.Path, 0750); err != nil {
			return fmt.Errorf("无法创建目录: %w", err)
		}
	}
	probe := path.Join(c.Path, ".weekly-write-test-"+common.RandomToken()[:12])
	stage = "create_probe"
	slog.Debug("创建SMB测试文件", "path", probe)
	f, err := r.Share.OpenFile(probe, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("目录不可写: %w", err)
	}
	stage = "write_probe"
	_, writeErr := f.Write([]byte("WeeklyReport SMB3 test"))
	closeErr := f.Close()
	// Always attempt removal, including after a failed write or read.
	defer func() {
		if removeErr := r.Share.Remove(probe); removeErr != nil {
			slog.Error("删除SMB测试文件失败", "path", probe, "error", SMBError(c, removeErr))
			if resultErr == nil {
				stage = "remove_probe"
				resultErr = fmt.Errorf("删除测试文件失败: %w", removeErr)
			}
		}
	}()
	if writeErr != nil {
		return fmt.Errorf("写入测试文件失败: %w", writeErr)
	}
	stage = "close_probe"
	if closeErr != nil {
		return fmt.Errorf("关闭测试文件失败: %w", closeErr)
	}
	stage = "read_probe"
	data, err := r.Share.ReadFile(probe)
	if err != nil {
		return fmt.Errorf("读取测试文件失败: %w", err)
	}
	if string(data) != "WeeklyReport SMB3 test" {
		return errors.New("测试文件读回内容不一致")
	}
	slog.Debug("SMB测试文件读回校验成功", "path", probe)

	slog.Debug("SMB测试文件写入成功，准备清理", "path", probe)
	return nil
}
func upload(share shareFiles, local, remote string) error {
	src, err := os.Open(local)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := share.OpenFile(remote+".part", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dst, src)
	closeErr := dst.Close()
	if copyErr != nil {
		return fmt.Errorf("上传文件内容失败: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("关闭上传文件失败: %w", closeErr)
	}
	if err := share.Rename(remote+".part", remote); err != nil {
		return fmt.Errorf("提交上传文件（重命名）失败: %w", err)
	}
	return nil
}
