package main

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func require(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}
func digest(path string) string {
	f, e := os.Open(path)
	must(e)
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	must(e)
	return fmt.Sprintf("%x", h.Sum(nil))
}
func locate(dir string) string {
	if dir == "" {
		if runtime.GOOS == "darwin" {
			home, e := os.UserHomeDir()
			must(e)
			dir = filepath.Join(home, "Library/Application Support/Steam/steamapps/common/Wax Heads")
		} else {
			exe, e := os.Executable()
			must(e)
			dir = filepath.Dir(exe)
		}
	}
	candidates := []string{"wax_heads.app/Contents/Resources/Wax Heads.pck", "Contents/Resources/Wax Heads.pck", "Wax Heads.pck", "wax_heads.pck", "WaxHeads.pck", ""}
	for _, name := range candidates {
		p := filepath.Join(dir, name)
		if info, e := os.Lstat(p); e == nil && info.Mode().IsRegular() && strings.EqualFold(filepath.Ext(p), ".pck") {
			return p
		}
	}
	panic("找不到游戏独立 PCK，请指定游戏目录或原版 PCK 路径。")
}

func apply(path, action string) {
	backup, receipt := path+".waxcn-original", path+".waxcn-receipt"
	if action == "restore" {
		b, e := os.ReadFile(receipt)
		must(e)
		require(strings.TrimSpace(string(b)) == digest(backup)+" "+digest(path), "游戏包或备份已变化，停止还原。")
		must(os.Rename(backup, path))
		must(os.Remove(receipt))
		return
	}
	require(action == "install", "请输入 1 安装或 2 还原")
	for _, p := range []string{backup, receipt} {
		_, e := os.Lstat(p)
		require(os.IsNotExist(e), "已有备份或安装记录，请先还原。")
	}
	f, e := os.Open(path)
	must(e)
	defer f.Close()
	info, e := f.Stat()
	must(e)
	tmp, e := os.MkdirTemp(filepath.Dir(path), ".wax-zh-")
	must(e)
	defer os.RemoveAll(tmp)
	dest := filepath.Join(tmp, "patched.pck")
	out, e := os.Create(dest)
	must(e)
	defer out.Close()
	build(f, out)
	must(out.Chmod(info.Mode().Perm()))
	must(out.Sync())
	must(out.Close())
	must(f.Close())
	hashes := digest(path) + " " + digest(dest)
	current, e := os.Stat(path)
	must(e)
	require(os.SameFile(info, current) && info.ModTime() == current.ModTime(), "安装期间游戏已更新，请重试。")
	must(os.Link(path, backup))
	installed := false
	defer func() {
		if !installed {
			os.Remove(backup)
		}
	}()
	log, e := os.OpenFile(receipt, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	must(e)
	defer func() {
		if !installed {
			os.Remove(receipt)
		}
	}()
	_, e = log.WriteString(hashes)
	closeErr := log.Close()
	must(e)
	must(closeErr)
	must(os.Rename(dest, path))
	installed = true
}

func main() {
	input := bufio.NewReader(os.Stdin)
	interactive := len(os.Args) == 1
	defer func() {
		err := recover()
		if err != nil {
			fmt.Fprintln(os.Stderr, "操作停止。", err)
		}
		if interactive {
			fmt.Println("按回车退出。")
			input.ReadString('\n')
		}
		if err != nil {
			os.Exit(1)
		}
	}()
	fmt.Println("Wax Heads 简体中文补丁 v0.1.0　请先退出游戏。")
	var action, dir string
	if interactive {
		fmt.Println("1  安装简体中文\n2  还原原版\n请选择并按回车")
		line, _ := input.ReadString('\n')
		action = strings.TrimSpace(line)
	} else {
		require(len(os.Args) <= 3, "install|restore [游戏路径]")
		action = os.Args[1]
		if len(os.Args) == 3 {
			dir = os.Args[2]
		}
	}
	switch action {
	case "1":
		action = "install"
	case "2":
		action = "restore"
	}
	path := locate(dir)
	fmt.Println(path)
	apply(path, action)
	if action == "restore" {
		fmt.Println("还原完成。")
	} else {
		fmt.Println("安装完成，请从 Steam 启动游戏。")
	}
}
