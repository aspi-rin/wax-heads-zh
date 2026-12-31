package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"github.com/klauspost/compress/zstd"
	"io"
	"os"
	"sort"
)

var le = binary.LittleEndian

func u32(n int) []byte                  { return le.AppendUint32(nil, uint32(n)) }
func field(s []byte) []byte             { return append(u32(len(s)), s...) }
func padded(s []byte, align int) []byte { return append(s, make([]byte, (-len(s))&(align-1))...) }

func project(src []byte) []byte {
	require(bytes.HasPrefix(src, []byte("ECFG")) && bytes.Contains(src, []byte("Wax Heads")) && !bytes.Contains(src, []byte("autoload/WaxCN")), "项目不匹配或已安装")
	le.PutUint32(src[4:], le.Uint32(src[4:])+1)
	value := append(u32(4), field([]byte("*res://echo_zh/reader.gd"))...)
	return bytes.Join([][]byte{src, field([]byte("autoload/WaxCN")), field(padded(value, 4))}, nil)
}

// Replace only line 200's word-count expression, keeping the token count unchanged.
func state(src []byte) []byte {
	require(bytes.HasPrefix(src, []byte("GDSCe\x00\x00\x00")), "脚本格式不匹配")
	raw := src[12:]
	if le.Uint32(src[8:]) != 0 {
		dec, err := zstd.NewReader(nil, zstd.WithDecoderMaxMemory(32<<20))
		must(err)
		defer dec.Close()
		raw, err = dec.DecodeAll(raw, nil)
		must(err)
	}
	require(fmt.Sprintf("%x", sha256.Sum256(raw)) == "25d4782165bf118401ffd0f64b31e7aaf45f2083b9c1ffdb61ad18ba26ef6a31", "计数脚本版本不匹配")
	id := func(i int) int { return 2 | (i << 8) }
	tokens := func(values ...int) []byte {
		var out []byte
		for _, v := range values {
			out = append(out, u32(128|v)...)
			out = append(out, u32(200)...)
		}
		return out
	}
	old := tokens(id(153), 81, id(158), 81, id(159), 77, 3|(28<<8), 78, 81, id(59), 77, 78)
	newExpr := tokens(id(249), 81, id(250), 77, id(153), 81, id(158), 79, id(153), 81, id(251), 78)
	off := 16
	for range 249 {
		off += 4 + 4*int(le.Uint32(raw[off:]))
	}
	require(bytes.Count(raw[off:], old) == 1, "找不到原版计数逻辑")
	out := append(src[:8:8], u32(0)...)
	out = append(out, u32(252)...)
	out = append(out, raw[4:off]...)
	for _, name := range []string{"WaxCN", "count_words", "translation_key"} {
		out = append(out, u32(len(name))...)
		for _, r := range name {
			out = append(out, u32(int(r)^0xb6b6b6b6)...)
		}
	}
	return append(out, bytes.Replace(raw[off:], old, newExpr, 1)...)
}

func read(f *os.File, n int) []byte {
	b := make([]byte, n)
	_, err := io.ReadFull(f, b)
	must(err)
	return b
}
func seek(f *os.File, p int64)   { _, err := f.Seek(p, io.SeekStart); must(err) }
func write(f *os.File, b []byte) { _, err := f.Write(b); must(err) }

func build(f, out *os.File) {
	h := read(f, 40)
	require(bytes.Equal(h[:24], []byte("GDPC\x03\x00\x00\x00\x04\x00\x00\x00\x05\x00\x00\x00\x01\x00\x00\x00\x02\x00\x00\x00")), "需要 Godot 4.5.1 的原版独立 PCK")
	base, index := int64(le.Uint64(h[24:])), int64(le.Uint64(h[32:]))
	info, err := f.Stat()
	must(err)
	require(base >= 40 && index > base && index < info.Size(), "资源目录损坏")
	seek(f, index)
	total := le.Uint32(read(f, 4))
	require(total < 500000, "资源数量异常")
	records := map[string][]byte{}
	for range total {
		size := int(le.Uint32(read(f, 4)))
		require(size > 0 && size <= 4096, "路径长度异常")
		key := string(bytes.TrimRight(read(f, size), "\x00"))
		require(records[key] == nil, "资源路径重复")
		records[key] = read(f, 36)
	}
	end, err := f.Seek(0, io.SeekCurrent)
	must(err)
	require(end == info.Size(), "资源目录格式异常")
	get := func(key string) []byte {
		r := records[key]
		require(r != nil, "缺少资源 "+key)
		n := le.Uint64(r[8:])
		require(n < 16<<20, "资源长度异常")
		seek(f, base+int64(le.Uint64(r)))
		return read(f, int(n))
	}
	const script = "scripts/storage/game_state.gdc"
	mo, words := localize(get("locale_data/en.po"))
	gd, proj := state(get(script)), project(get("project.binary"))
	seek(f, 0)
	_, err = io.CopyN(out, f, index)
	must(err)
	add := func(key string, b []byte) {
		pos, e := out.Seek(0, io.SeekCurrent)
		must(e)
		rec := le.AppendUint64(nil, uint64(pos-base))
		rec = le.AppendUint64(rec, uint64(len(b)))
		hash := md5.Sum(b) // Godot directory field
		records[key] = append(append(rec, hash[:]...), u32(0)...)
		write(out, b)
		write(out, make([]byte, (-(pos+int64(len(b))))&15))
	}
	add(script, gd)
	add("project.binary", proj)
	add("echo_zh/reader.gd", reader)
	add("echo_zh/zh_CN.mo", mo)
	add("echo_zh/words.json", words)
	pos, err := out.Seek(0, io.SeekCurrent)
	must(err)
	names := make([]string, 0, len(records))
	for name := range records {
		names = append(names, name)
	}
	sort.Strings(names)
	var table bytes.Buffer
	table.Write(u32(len(names)))
	for _, name := range names {
		table.Write(field(padded([]byte(name), 4)))
		table.Write(records[name])
	}
	write(out, table.Bytes())
	seek(out, 32)
	write(out, le.AppendUint64(nil, uint64(pos)))
}
