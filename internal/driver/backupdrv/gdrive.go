package backupdrv

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type GDriveConfig struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	RefreshToken string `json:"refresh_token"`
}

func GDriveAuthURL(clientID, redirectURI, state string) string {
	v := url.Values{}
	v.Set("client_id", clientID)
	v.Set("redirect_uri", redirectURI)
	v.Set("response_type", "code")
	v.Set("scope", "https://www.googleapis.com/auth/drive.file")
	v.Set("access_type", "offline")
	v.Set("prompt", "consent")
	v.Set("state", state)
	return "https://accounts.google.com/o/oauth2/v2/auth?" + v.Encode()
}

func ExchangeGDriveCode(clientID, clientSecret, code, redirectURI string) (string, error) {
	v := url.Values{}
	v.Set("client_id", clientID)
	v.Set("client_secret", clientSecret)
	v.Set("code", code)
	v.Set("redirect_uri", redirectURI)
	v.Set("grant_type", "authorization_code")

	resp, err := (&http.Client{Timeout: 15 * time.Second}).PostForm("https://oauth2.googleapis.com/token", v)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var tok struct {
		RefreshToken string `json:"refresh_token"`
		Error        string `json:"error"`
		ErrorDesc    string `json:"error_description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return "", err
	}
	if tok.RefreshToken == "" {
		return "", fmt.Errorf("oauth token error: %s %s", tok.Error, tok.ErrorDesc)
	}
	return tok.RefreshToken, nil
}

func RefreshAccessToken(cfg GDriveConfig) (string, error) {
	v := url.Values{}
	v.Set("client_id", cfg.ClientID)
	v.Set("client_secret", cfg.ClientSecret)
	v.Set("refresh_token", cfg.RefreshToken)
	v.Set("grant_type", "refresh_token")

	resp, err := (&http.Client{Timeout: 15 * time.Second}).PostForm("https://oauth2.googleapis.com/token", v)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var tok struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil {
		return "", err
	}
	if tok.AccessToken == "" {
		return "", fmt.Errorf("gdrive refresh failed: %s", tok.Error)
	}
	return tok.AccessToken, nil
}

func ensureFolder(accessToken, name, parentID string) (string, error) {
	q := fmt.Sprintf("name='%s' and mimeType='application/vnd.google-apps.folder' and trashed=false", strings.ReplaceAll(name, "'", "\\'"))
	if parentID != "" {
		q += fmt.Sprintf(" and '%s' in parents", parentID)
	}
	u := "https://www.googleapis.com/drive/v3/files?fields=files(id,name)&q=" + url.QueryEscape(q)
	req, _ := http.NewRequest(http.MethodGet, u, nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var list struct {
		Files []struct {
			ID string `json:"id"`
		} `json:"files"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err == nil && len(list.Files) > 0 {
		return list.Files[0].ID, nil
	}

	meta := map[string]any{
		"name":     name,
		"mimeType": "application/vnd.google-apps.folder",
	}
	if parentID != "" {
		meta["parents"] = []string{parentID}
	}
	b, _ := json.Marshal(meta)
	creq, _ := http.NewRequest(http.MethodPost, "https://www.googleapis.com/drive/v3/files", bytes.NewReader(b))
	creq.Header.Set("Authorization", "Bearer "+accessToken)
	creq.Header.Set("Content-Type", "application/json")
	cresp, err := (&http.Client{Timeout: 15 * time.Second}).Do(creq)
	if err != nil {
		return "", err
	}
	defer cresp.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(cresp.Body).Decode(&created); err != nil || created.ID == "" {
		return "", fmt.Errorf("failed to create gdrive folder %s", name)
	}
	return created.ID, nil
}

func UploadToGDrive(cfg GDriveConfig, domain, localPath string) (string, error) {
	token, err := RefreshAccessToken(cfg)
	if err != nil {
		return "", err
	}
	rootID, err := ensureFolder(token, "NusaPanel Backups", "")
	if err != nil {
		return "", err
	}
	domID, err := ensureFolder(token, domain, rootID)
	if err != nil {
		return "", err
	}

	f, err := os.Open(localPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	pr, pwPipe := io.Pipe()
	mw := multipart.NewWriter(pwPipe)
	go func() {
		defer pwPipe.Close()
		metaPartHdr := make(textproto.MIMEHeader)
		metaPartHdr.Set("Content-Type", "application/json; charset=UTF-8")
		pw, err := mw.CreatePart(metaPartHdr)
		if err != nil {
			_ = pwPipe.CloseWithError(err)
			return
		}
		metaJSON, _ := json.Marshal(map[string]any{
			"name":    filepath.Base(localPath),
			"parents": []string{domID},
		})
		if _, err := pw.Write(metaJSON); err != nil {
			_ = pwPipe.CloseWithError(err)
			return
		}

		filePartHdr := make(textproto.MIMEHeader)
		filePartHdr.Set("Content-Type", "application/gzip")
		fw, err := mw.CreatePart(filePartHdr)
		if err != nil {
			_ = pwPipe.CloseWithError(err)
			return
		}
		if _, err := io.Copy(fw, f); err != nil {
			_ = pwPipe.CloseWithError(err)
			return
		}
		_ = mw.Close()
	}()

	req, _ := http.NewRequest(http.MethodPost, "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart", pr)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "multipart/related; boundary="+mw.Boundary())
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("gdrive upload HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || out.ID == "" {
		return "", fmt.Errorf("gdrive upload missing file id")
	}
	return out.ID, nil
}

func DownloadFromGDrive(cfg GDriveConfig, fileID, dstPath string) error {
	token, err := RefreshAccessToken(cfg)
	if err != nil {
		return err
	}
	req, _ := http.NewRequest(http.MethodGet, "https://www.googleapis.com/drive/v3/files/"+url.PathEscape(fileID)+"?alt=media", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gdrive download HTTP %d", resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o750); err != nil {
		return err
	}
	outF, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(outF, io.LimitReader(resp.Body, 2<<30))
	_ = outF.Close()
	return copyErr
}

func DeleteFromGDrive(cfg GDriveConfig, fileID string) error {
	if fileID == "" {
		return nil
	}
	token, err := RefreshAccessToken(cfg)
	if err != nil {
		return err
	}
	req, _ := http.NewRequest(http.MethodDelete, "https://www.googleapis.com/drive/v3/files/"+url.PathEscape(fileID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	return nil
}
