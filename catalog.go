package main

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//go:embed data/zh.json
var translations []byte

//go:embed data/reader.gd
var reader []byte

type catalog struct {
	Lines []string
	Extra map[string]string
	Words json.RawMessage
}

// Rows follow the game's PO order. Refuse any other revision before pairing them.
func localize(po []byte) ([]byte, []byte) {
	require(fmt.Sprintf("%x", sha256.Sum256(po)) == "0351344a0fd4fe2bf78068629a3f215c39391ffc27a0a9839c3fabd12af28176", "英文文本版本不匹配")
	var c catalog
	must(json.Unmarshal(translations, &c))
	items := c.Extra
	index := 0
	for _, block := range strings.Split(string(po), "\n\n") {
		var key, id string
		var active *string
		for _, line := range strings.Split(block, "\n") {
			switch {
			case strings.HasPrefix(line, "msgctxt "):
				active = &key
				line = line[8:]
			case strings.HasPrefix(line, "msgid "):
				active = &id
				line = line[6:]
			case strings.HasPrefix(line, "\"") && active != nil:
			default:
				active = nil
				continue
			}
			value, err := strconv.Unquote(line)
			must(err)
			*active += value
		}
		if id == "" {
			continue
		}
		if key != "" {
			id = key + "\x04" + id
		}
		require(index < len(c.Lines) && c.Lines[index] != "" && items[id] == "", "翻译条目异常")
		items[id] = c.Lines[index]
		index++
	}
	require(index == 9940 && len(items) == 9956, "翻译数量不符")
	items[""] = "Language: zh_CN\nContent-Type: text/plain; charset=UTF-8\nPlural-Forms: nplurals=1; plural=0;\n"
	var counts bytes.Buffer
	must(json.Compact(&counts, c.Words))
	return encodeMO(items), counts.Bytes()
}

// GNU MO, little endian, sorted originals followed by their translations.
func encodeMO(items map[string]string) []byte {
	keys := make([]string, 0, len(items))
	for k := range items {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	n := len(keys)
	data := make([]byte, 28+16*n)
	for i, v := range []int{0x950412de, 0, n, 28, 28 + 8*n, 0, len(data)} {
		le.PutUint32(data[i*4:], uint32(v))
	}
	for j := 0; j < 2*n; j++ {
		s := keys[j%n]
		if j >= n {
			s = items[s]
		}
		row := data[28+8*j:]
		le.PutUint32(row, uint32(len(s)))
		le.PutUint32(row[4:], uint32(len(data)))
		data = append(data, s...)
		data = append(data, 0)
	}
	return data
}
