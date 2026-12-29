package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/circodeflow/WeeklyReport/common"
	smb "github.com/cloudsoda/go-smb2"
	"io"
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

type remoteShare struct {
	Share *smb.Share
	Close func()
}

func connectSMB(ctx context.Context, c SMBConfig) (remoteShare, error) {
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
	session, err := d.Dial(ctx, net.JoinHostPort(c.Host, strconv.Itoa(c.Port)))
	if err != nil {
		return remoteShare{}, fmt.Errorf("SMB3连接失败: %w", err)
	}
	session = session.WithContext(ctx)
	share, err := session.Mount(c.Share)
	if err != nil {
		session.Logoff()
		return remoteShare{}, fmt.Errorf("无法打开共享: %w", err)
	}
	return remoteShare{share, func() { share.Umount(); session.Logoff() }}, nil
}
func (a *App) TestSMB(c SMBConfig) error {
	old, err := a.Settings(true)
	if err != nil {
		return err
	}
	if c.Password == "" {
		c.Password = old.SMB.Password
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := connectSMB(ctx, c)
	if err != nil {
		return err
	}
	defer r.Close()
	if c.Path != "" {
		if err = r.Share.MkdirAll(c.Path, 0750); err != nil {
			return fmt.Errorf("无法创建目录: %w", err)
		}
	}
	probe := path.Join(c.Path, ".weekly-write-test-"+common.RandomToken()[:12])
	f, err := r.Share.OpenFile(probe, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("目录不可写: %w", err)
	}
	_, err = f.Write([]byte("WeeklyReport SMB3 test"))
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	removeErr := r.Share.Remove(probe)
	if err == nil {
		err = removeErr
	}
	return err
}
func upload(share *smb.Share, local, remote string) error {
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
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	return share.Rename(remote+".part", remote)
}
