// Lanceur Windows « Anglais technique – Révisions ».
// Installe l'appli (HTML embarqué) dans %LOCALAPPDATA%\AnglaisTechnique puis
// l'ouvre dans une fenêtre d'application Edge (ou Chrome, sinon le navigateur par défaut).
package main

import (
	"bytes"
	_ "embed"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

//go:embed app.html
var app []byte

func main() {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "AnglaisTechnique")
	_ = os.MkdirAll(dir, 0o755)
	file := filepath.Join(dir, "Anglais-technique.html")
	if old, err := os.ReadFile(file); err != nil || !bytes.Equal(old, app) {
		_ = os.WriteFile(file, app, 0o644)
	}
	u := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(file)}).String()

	pf, pf86 := os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")
	browsers := []string{
		filepath.Join(pf86, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(pf86, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(base, `Google\Chrome\Application\chrome.exe`),
	}
	for _, b := range browsers {
		if _, err := os.Stat(b); err == nil {
			if start(b, "--app="+u, "--window-size=1400,900") == nil {
				return
			}
		}
	}
	_ = start("rundll32", "url.dll,FileProtocolHandler", file)
}

func start(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Start()
}
