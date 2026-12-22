package mkvlib

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/MkvAutoSubset/MkvAutoSubset/mkvlib/c"
	"github.com/MkvAutoSubset/MkvAutoSubset/mkvlib/parser"
	"github.com/MkvAutoSubset/MkvAutoSubset/mkvlib/parser/sfnt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type fontInfo struct {
	file         string
	runes        []rune
	family       string
	index        int
	matchedName  string
	oldNames     []string
	newName      string
	matchedNames []string
	fileRunes    map[string]map[rune]bool
}

type fontCache struct {
	File     string     `json:"file"`
	Fonts    [][]string `json:"fonts"`
	Types    [][]string `json:"types"`
	Versions []string   `json:"versions,omitempty"`
	Size     int64      `json:"size,omitempty"`
	Mtime    int64      `json:"mtime,omitempty"`
}

type cacheInfo struct {
	File     string
	Names    [][]map[string]bool
	Versions []string
	Mtime    int64
}

type localFontMeta struct {
	names    [][]map[string]bool
	versions []string
	mtime    int64
}

type fontCandidate struct {
	file    string
	index   int
	name    string
	version string
	mtime   int64
	isOTF   bool
}

var (
	fontVersionMultiRegex  = regexp.MustCompile(`(\d+(?:\.\d+)+)`)
	fontVersionSingleRegex = regexp.MustCompile(`(\d+)`)
)

func extractFontVersion(id5 []string) string {
	fallback := ""
	for _, raw := range id5 {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if fallback == "" {
			fallback = v
		}
		if fontVersionSingleRegex.MatchString(v) {
			return v
		}
	}
	return fallback
}

func parseVersionToken(v string) (isMultiSeg bool, segs []int, floatVal float64, ok bool) {
	if m := fontVersionMultiRegex.FindStringSubmatch(v); len(m) > 1 {
		parts := strings.Split(m[1], ".")
		if len(parts) == 2 {
			if f, err := strconv.ParseFloat(m[1], 64); err == nil {
				maj, _ := strconv.Atoi(parts[0])
				min, _ := strconv.Atoi(parts[1])
				return false, []int{maj, min}, f, true
			}
		}
		nums := make([]int, 0, len(parts))
		for _, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil {
				return false, nil, 0, false
			}
			nums = append(nums, n)
		}
		return true, nums, 0, len(nums) > 0
	}
	if m := fontVersionSingleRegex.FindStringSubmatch(v); len(m) > 1 {
		if f, err := strconv.ParseFloat(m[1], 64); err == nil {
			n, _ := strconv.Atoi(m[1])
			return false, []int{n}, f, true
		}
	}
	return false, nil, 0, false
}

func compareFontVersions(v1, v2 string) int {
	m1, s1, f1, ok1 := parseVersionToken(v1)
	m2, s2, f2, ok2 := parseVersionToken(v2)
	if ok1 != ok2 {
		if ok1 {
			return 1
		}
		return -1
	}
	if !ok1 {
		return 0
	}
	if !m1 && !m2 {
		diff := f1 - f2
		if diff > 1e-9 {
			return 1
		}
		if diff < -1e-9 {
			return -1
		}
		return 0
	}
	maxLen := len(s1)
	if len(s2) > maxLen {
		maxLen = len(s2)
	}
	for i := 0; i < maxLen; i++ {
		n1, n2 := 0, 0
		if i < len(s1) {
			n1 = s1[i]
		}
		if i < len(s2) {
			n2 = s2[i]
		}
		if n1 > n2 {
			return 1
		}
		if n1 < n2 {
			return -1
		}
	}
	return 0
}

func sortFontCandidates(candidates []fontCandidate) {
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		// Strategy 1: prefer .ttf/.ttc over .otf for stability & player compatibility
		if a.isOTF != b.isOTF {
			return !a.isOTF
		}
		// Within the same format group, prefer newer font version
		if cmp := compareFontVersions(a.version, b.version); cmp != 0 {
			return cmp > 0
		}
		// Then newer modification time
		if a.mtime != b.mtime {
			return a.mtime > b.mtime
		}
		// Deterministic tiebreaker
		if a.file != b.file {
			return a.file < b.file
		}
		return a.index < b.index
	})
}

type assProcessor struct {
	files     []string
	_files    []string
	_fonts    string
	output    string
	m         map[string]*fontInfo
	fonts     []string
	subtitles map[string]string
	lcb       logCallback
	cache     []cacheInfo
	seps      []string
	rename    bool
	check     bool
	strict    bool
	workers   int
}

func (self *assProcessor) getLength(p string) time.Duration {
	f, err := openFile(p, true, false)
	if err != nil {
		return 0
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return 0
	}
	str := string(data)
	opt := parser.SSAOptions{}
	subtitle, err := parser.ReadFromSSAWithOptions(strings.NewReader(str), opt)
	if err == nil {
		var s, e time.Duration
		for _, v := range subtitle.Items {
			if v.StartAt < s {
				s = v.StartAt
			}
			if v.EndAt > e {
				e = v.EndAt
			}
		}
		return e - s
	}
	return 0
}

func restoreSubsetted(str string) string {
	reg := regexp.MustCompile(`; Font [Ss]ubset: (\w+) - ([\S ]+)`)
	x := 1
	y := 2
	s := "; Font subset restore: ${1} - ${2}"
	if strings.Contains(str, "[Assfonts Rename Info]") {
		str = strings.Replace(str, "[Assfonts Rename Info]", "[Assfonts Rename Restore Info]", 1)
		reg = regexp.MustCompile(`([\S ]+) ---- (\w+)`)
		x = 2
		y = 1
		s = `${2} - ${1}`
	}
	for _, v := range reg.FindAllStringSubmatch(str, -1) {
		if len(v) > 2 {
			_reg, _ := regexp.Compile(fmt.Sprintf(`(Style:[^,\r\n]+,|\\fn)(@?)%s([,\\\}])`, v[x]))
			if _reg.MatchString(str) {
				r := fmt.Sprintf("${1}${2}%s${3}", v[y])
				str = _reg.ReplaceAllString(str, r)
				str = reg.ReplaceAllString(str, s)
				printLog(nil, logWarning, `Font subset restore: "%s" -> "%s".`, v[x], v[y])
			}
		}
	}
	return str
}

func (self *assProcessor) parse() bool {
	ec := 0
	self.seps = []string{"-", " "}
	self.subtitles = make(map[string]string)
	for _, file := range self.files {
		f, err := openFile(file, true, false)
		if err != nil {
			ec++
		} else {
			data, err := io.ReadAll(f)
			if err == nil {
				str := toUTF8(data)
				str = restoreSubsetted(str)
				self.subtitles[file] = str
			} else {
				ec++
			}
		}
		if ec > 0 {
			printLog(self.lcb, logError, `Failed to read the ass file: "%s"`, file)
		}
		_ = f.Close()
	}
	if ec == 0 {
		opt := parser.SSAOptions{}
		reg, _ := regexp.Compile(`\\[^\r\n\\\}]+`)
		_reg, _ := regexp.Compile(`\\fn@?(.*)`)
		__reg, _ := regexp.Compile(`\\([bir])(.*)`)
		___reg, _ := regexp.Compile(`nd[xyz]?\d+`)
		____reg, _ := regexp.Compile(`\d`)
		m := make(map[string]string)
		fileMap := make(map[string]map[string]map[rune]bool)
		for k, v := range self.subtitles {
			subtitle, err := parser.ReadFromSSAWithOptions(strings.NewReader(v), opt)
			if err != nil {
				ec++
				printLog(self.lcb, logError, `Failed to parse the ass file: "%s" [%s]`, k, err)
				continue
			}
			for _, item := range subtitle.Items {
				name := ""
				_b := *item.Style.InlineStyle.SSABold
				_i := *item.Style.InlineStyle.SSAItalic
				for _, _item := range item.Lines {
					for _, __item := range _item.Items {
						if __item.InlineStyle != nil {
							items := reg.FindAllString(__item.InlineStyle.SSAEffect, -1)
							for _, ___item := range items {
								arr := _reg.FindStringSubmatch(___item)
								if len(arr) > 1 {
									name = arr[1]
									continue
								}
								_arr := __reg.FindAllStringSubmatch(___item, -1)
								for _, v := range _arr {
									if len(v) > 2 {
										switch v[1] {
										case "b":
											i, err := strconv.Atoi(v[2])
											if err == nil {
												if i == 0 || (i > 1 && i < 612) {
													_b = false
												} else if i == 1 || i > 611 {
													_b = true
												}
											}
											break
										case "i":
											_i = v[2] == "1"
											break
										case "r":
											if ___reg.MatchString(v[2]) {
												break
											}
											if v[2] == "*Default" {
												v[2] = "Default"
											}
											if v[2] == "" {
												name = ""
												_b = *item.Style.InlineStyle.SSABold
												_i = *item.Style.InlineStyle.SSAItalic
											} else if s, ok := subtitle.Styles[v[2]]; ok {
												name = s.InlineStyle.SSAFontName
												_b = *s.InlineStyle.SSABold
												_i = *s.InlineStyle.SSAItalic
											} else {
												printLog(self.lcb, logError, `Not found style in the ass file:"%s" [%s].`, k, v[2])
												ec++
											}
											break
										}
									}
								}
							}
						}
						if name == "" || name == "0" {
							name = item.Style.InlineStyle.SSAFontName
						}
						if strings.HasPrefix(name, "@") && len(name) > 1 {
							name = name[1:]
						}
						arr := make([]string, 0)
						if _b {
							arr = append(arr, "Bold")
						}
						if _i {
							arr = append(arr, "Italic")
						}
						if !_b && !_i {
							arr = append(arr, "Regular")
						}
						_name := fmt.Sprintf("%s^%s", name, strings.Join(arr, " "))
						text := strings.ReplaceAll(strings.ReplaceAll(__item.Text, "\\n", ""), "\\N", "")
						s := m[_name] + text
						if len(s) > 1000 {
							s = stringDeduplication(s)
						}
						m[_name] = s
						if text != "" {
							if fileMap[_name] == nil {
								fileMap[_name] = make(map[string]map[rune]bool)
							}
							if fileMap[_name][k] == nil {
								fileMap[_name][k] = make(map[rune]bool)
							}
							for _, r := range text {
								fileMap[_name][k][r] = true
							}
						}
					}
				}
			}
		}
		self.m = make(map[string]*fontInfo)
		for k, v := range m {
			if v != "" {
				if ____reg.MatchString(v) {
					v += "0123456789"
				}
				v += "a\u0020\u00a0"
				self.m[k] = new(fontInfo)
				self.m[k].runes = []rune(v)
				self.m[k].fileRunes = fileMap[k]
			}
		}
		if len(self.m) == 0 {
			printLog(self.lcb, logWarning, `Not found item in the ass file(s): "%d"`, len(self.files))
		}
	}
	return ec == 0
}

func (self *assProcessor) getFontsList() [][]string {
	if !self.parse() {
		return nil
	}
	list := make([]string, 0)
	for k, _ := range self.m {
		list = append(list, k)
	}
	list2 := make([]string, 0)
	if self.check {
		list2 = self.matchFonts()
	}
	sort.Strings(list)
	sort.Strings(list2)
	return [][]string{list, list2}
}

func (self *assProcessor) getFontMeta(p string) ([][]map[string]bool, []string) {
	w := func(_font *sfnt.Font) ([]map[string]bool, string) {
		names := make(map[string]bool)
		types := make(map[string]bool)
		id1, _ := _font.Name(nil, sfnt.NameIDFamily)
		id2, _ := _font.Name(nil, sfnt.NameIDSubfamily)
		id4, _ := _font.Name(nil, sfnt.NameIDFull)
		id5, _ := _font.Name(nil, sfnt.NameIDVersion)
		id6, _ := _font.Name(nil, sfnt.NameIDPostScript)
		if id1 != nil {
			for _, v := range id1 {
				if v != "" {
					names[v] = true
				}
			}
		}
		if id4 != nil {
			for _, v := range id4 {
				if v != "" {
					names[v] = true
				}
			}
		}
		if id6 != nil {
			for _, v := range id6 {
				if v != "" {
					names[v] = true
				}
			}
		}
		if id2 != nil {
			for _, v := range id2 {
				if v != "" {
					types[v] = true
				}
			}
		}
		return []map[string]bool{names, types}, extractFontVersion(id5)
	}
	list := make([][]map[string]bool, 0)
	versions := make([]string, 0)
	f, err := openFile(p, true, false)
	defer func() { _ = f.Close() }()
	if err == nil {
		data, err := io.ReadAll(f)
		if err == nil {
			fonts := make([]*sfnt.Font, 0)
			if strings.HasSuffix(strings.ToLower(p), ".ttc") {
				c, err := sfnt.ParseCollection(data)
				if err == nil {
					l := c.NumFonts()
					for i := 0; i < l; i++ {
						_f, err := c.Font(i)
						if err == nil {
							if g, _ := _f.GlyphIndex(nil, '\u0020'); g == 0 {
								printLog(self.lcb, logWarning, `Font: "%s"[%d] is not defined '\u0020',skip.`, p, i)
							} else {
								fonts = append(fonts, _f)
							}
						}
					}
				}
			} else {
				_f, err := sfnt.Parse(data)
				if err == nil {
					if g, _ := _f.GlyphIndex(nil, '\u0020'); g == 0 {
						printLog(self.lcb, logWarning, `Font: "%s" is not defined '\u0020',skip.`, p)
					} else {
						fonts = append(fonts, _f)
					}
				}
			}
			for _, _font := range fonts {
				nt, ver := w(_font)
				list = append(list, nt)
				versions = append(versions, ver)
			}
		}
	}
	return list, versions
}

func (self *assProcessor) getFontName(p string) [][]map[string]bool {
	list, _ := self.getFontMeta(p)
	return list
}

func (self *assProcessor) getFontsMeta(files []string) map[string]localFontMeta {
	l := len(files)
	wg := new(sync.WaitGroup)
	wg.Add(l)
	m := new(sync.Mutex)
	_m := make(map[string]localFontMeta)
	for _, item := range files {
		go func(_item string) {
			names, versions := self.getFontMeta(_item)
			if len(names) > 0 {
				var mtime int64
				if fi, err := os.Stat(_item); err == nil {
					mtime = fi.ModTime().UnixNano()
				}
				m.Lock()
				_m[_item] = localFontMeta{names: names, versions: versions, mtime: mtime}
				m.Unlock()
			}
			wg.Done()
		}(item)
	}
	wg.Wait()
	return _m
}

func (self *assProcessor) checkFontMissing(f *fontInfo, i int, c bool) bool {
	_str := ""
	_f, err := os.Open(f.file)
	if err == nil {
		defer func() { _ = _f.Close() }()
		data, err := io.ReadAll(_f)
		if err == nil {
			var _font *sfnt.Font
			if strings.HasSuffix(strings.ToLower(f.file), ".ttc") {
				c, err := sfnt.ParseCollection(data)
				if err == nil {
					_font, _ = c.Font(f.index)
				}
			} else {
				_font, _ = sfnt.Parse(data)
			}
			if _font != nil {
				for _, r := range f.runes {
					if r == '\u00a0' || r == '\u0009' {
						continue
					}
					n, _ := _font.GlyphIndex(nil, r)
					if n == 0 {
						_str += string(r)
					}
				}
			} else {
				return false
			}
		}
	} else {
		return false
	}
	h := "N"
	if c {
		h = "C"
	}
	if _str != "" {
		_str = stringDeduplication(_str)
		printLog(self.lcb, logWarning, `{%s%02d}Font [%s] -> "%s"[%d] missing char(s): "%s"`, h, i, f.matchedName, f.file, f.index, _str)
		if len(f.fileRunes) > 0 {
			missingRunes := []rune(_str)
			assFiles := make([]string, 0, len(f.fileRunes))
			for assFile := range f.fileRunes {
				assFiles = append(assFiles, assFile)
			}
			sort.Strings(assFiles)
			for _, assFile := range assFiles {
				used := f.fileRunes[assFile]
				var perFile []rune
				for _, r := range missingRunes {
					if used[r] {
						perFile = append(perFile, r)
					}
				}
				if len(perFile) > 0 {
					printLog(self.lcb, logWarning, `  -> Subtitle "%s" missing char(s): "%s"`, filepath.Base(assFile), string(perFile))
				}
			}
		}
	}
	return _str == ""
}

func (self *assProcessor) matchFonts() []string {
	fonts := findFonts(self._fonts)
	m := self.getFontsMeta(fonts)
	_count := make(map[string]int)
	w := func(fb int) {
		for k, _ := range self.m {
			_k := strings.Split(k, "^")
			if self.m[k].file != "" || (fb == 1 && _k[1] == "Regular") {
				continue
			}
			if fb > 0 && _k[1] != "Regular" {
				if fb == 1 {
					printLog(self.lcb, logWarning, `Font fallback:[%s^%s] -> [%s^Regular]`, _k[0], _k[1], _k[0])
				}
				_k[1] = "Regular"
			}
			candidates := make([]fontCandidate, 0)
			for __k, meta := range m {
				isOTF := strings.EqualFold(filepath.Ext(__k), ".otf")
				for ___k, _v := range meta.names {
					if n := self.matchFontName(_v, _k, fb == 2); n != "" {
						ver := ""
						if ___k < len(meta.versions) {
							ver = meta.versions[___k]
						}
						candidates = append(candidates, fontCandidate{
							file:    __k,
							index:   ___k,
							name:    n,
							version: ver,
							mtime:   meta.mtime,
							isOTF:   isOTF,
						})
					}
				}
			}
			sortFontCandidates(candidates)
			for _, cand := range candidates {
				self.m[k].file = cand.file
				self.m[k].index = cand.index
				self.m[k].matchedName = cand.name
				if self.check {
					_count[cand.name]++
					if !self.checkFontMissing(self.m[k], _count[_k[0]], false) && self.strict {
						self.m[k].file = ""
						self.m[k].index = 0
						continue
					}
				}
				self.m[k].family = _k[1]
				break
			}
			if self.m[k].file != "" {
				continue
			}
			if f, i, n := self.matchCache(fmt.Sprintf("%s^%s", _k[0], _k[1]), k, fb == 2); f != "" {
				self.m[k].file, self.m[k].index, self.m[k].matchedName = f, i, n
				self.m[k].family = _k[1]
			}
		}
	}
	w(0)
	w(1)
	w(2)
	el := make([]string, 0)
	keys := make([]string, 0, len(self.m))
	for k := range self.m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if self.m[k].file == "" {
			el = append(el, k)
			if len(self.m[k].fileRunes) > 0 {
				assFiles := make([]string, 0, len(self.m[k].fileRunes))
				for assFile := range self.m[k].fileRunes {
					assFiles = append(assFiles, fmt.Sprintf(`"%s"`, filepath.Base(assFile)))
				}
				sort.Strings(assFiles)
				printLog(self.lcb, logError, `Missing the font: "%s" (used by: %s).`, k, strings.Join(assFiles, ", "))
			} else {
				printLog(self.lcb, logError, `Missing the font: "%s".`, k)
			}
		}
	}
	return el
}

func (self *assProcessor) matchFontName(m []map[string]bool, _k []string, b bool) string {
	names := make(map[string]string)
	_name := strings.TrimSpace(_k[0])
	_family := _k[1]
	names[_name] = _family
	names[strings.ToLower(_name)] = _family
	if !m[1][_family] {
		for _, v := range self.seps {
			l := strings.LastIndex(_name, v)
			if l > -1 && l < len(_name)-1 {
				tk := _name[l+1:]
				names[_name] = tk
				names[strings.ToLower(_name)] = tk
			}
		}
	}
	for name, _ := range m[0] {
		for family, _ := range m[1] {
			if name != "" && family != "" {
				if names[name] == family {
					return name
				}
				if b && names[strings.ToLower(name)] == family {
					printLog(self.lcb, logSWarning, `Font bottom fallback:[%s^%s] -> [%s^%s]`, _name, _family, name, family)
					return name
				}
			}
		}
		if b && (_name == name || strings.ToLower(_name) == strings.ToLower(name)) {
			if len(m[1]) > 0 {
				families := make([]string, 0)
				for family, _ := range m[1] {
					if family == "" {
						continue
					}
					if family == "Regular" {
						return ""
					}
					families = append(families, family)
				}
				if len(families) > 1 {
					printLog(self.lcb, logSWarning, `Font bottom fallback:[%s^%s] -> [%s^(%s)]`, _name, _family, name, strings.Join(families, ","))
				} else {
					printLog(self.lcb, logSWarning, `Font bottom fallback:[%s^%s] -> [%s^%s]`, _name, _family, name, families[0])
				}
			} else {
				printLog(self.lcb, logSWarning, `Font bottom fallback:[%s^%s] -> [%s]`, _name, _family, name)
			}
			return name
		}
	}
	return ""
}

func (self *assProcessor) reMap() bool {
	m := make(map[string]*fontInfo)
	for k, v := range self.m {
		if v.file == "" {
			continue
		}
		_k := strings.Split(k, "^")[0]
		_f := fmt.Sprintf("%s.%d", v.file, v.index)
		if _, ok := m[_f]; !ok {
			m[_f] = v
			m[_f].oldNames = []string{_k}
			m[_f].matchedNames = []string{v.matchedName}
		} else {
			m[_f].runes = append(m[_f].runes, v.runes...)
			m[_f].oldNames = append(m[_f].oldNames, _k)
			m[_f].matchedNames = append(m[_f].matchedNames, v.matchedName)
			if len(v.fileRunes) > 0 {
				if m[_f].fileRunes == nil {
					m[_f].fileRunes = make(map[string]map[rune]bool)
				}
				for assFile, rset := range v.fileRunes {
					if m[_f].fileRunes[assFile] == nil {
						m[_f].fileRunes[assFile] = make(map[rune]bool)
					}
					for r := range rset {
						m[_f].fileRunes[assFile][r] = true
					}
				}
			}
		}
	}
	fontNameMap := make(map[string][]string)
	err := false
	for file, font := range m {
		font.oldNames = stringArrayDeduplication(font.oldNames)
		font.matchedNames = stringArrayDeduplication(font.matchedNames)
		printLog(self.lcb, logInfo, `Font selected:[%s]^%s -> "%s"[%d]`, strings.Join(font.oldNames, ","), font.family, font.file, font.index)
		if len(font.oldNames) > 1 {
			logLevel := logSWarning
			if self.check && self.strict {
				logLevel = logError
				err = true
			}
			if len(font.fileRunes) > 0 {
				assFiles := make([]string, 0, len(font.fileRunes))
				for assFile := range font.fileRunes {
					assFiles = append(assFiles, fmt.Sprintf(`"%s"`, filepath.Base(assFile)))
				}
				sort.Strings(assFiles)
				printLog(self.lcb, logLevel, `Font names:[%s] correspond to the same font file (used by: %s). please ensure compliance with ass standards.`, strings.Join(font.oldNames, ","), strings.Join(assFiles, ", "))
			} else {
				printLog(self.lcb, logLevel, `Font names:[%s] correspond to the same font file. please ensure compliance with ass standards.`, strings.Join(font.oldNames, ","))
			}
		}
		if !err {
			for _, name := range font.matchedNames {
				fontNameMap[name] = append(fontNameMap[name], file)
			}
		}
	}
	if err {
		return false
	}
	uniqueMap := make(map[string]int)
	newNames := make(map[string]string)
	for name, files := range fontNameMap {
		count := len(files)
		for _, file := range files {
			if uniqueMap[file] < count {
				font := m[file]
				_name := font.matchedName
				if count > 1 {
					font.oldNames = append(font.oldNames, _name)
					font.matchedName = name
					_name = name
				}
				newName := newNames[_name]
				if newName == "" {
					newName = randomStr(8)
					newNames[_name] = newName
				}
				font.newName = newName
				uniqueMap[file] = count
			}
		}
	}
	self.m = m
	return true
}

func (self *assProcessor) createFontSubset(font *fontInfo) bool {
	_, n, e, _ := splitPath(font.file)
	e = strings.ToLower(e)
	if e == ".ttc" {
		e = ".ttf"
	}
	if os.MkdirAll(self.output, os.ModePerm) != nil {
		printLog(self.lcb, logError, "Failed to create the output folder.")
		return false
	}
	str := string(font.runes)
	str = stringDeduplication(str)
	n = font.newName
	if !self.rename {
		n = font.matchedName
	}
	dest := "Processed by " + LibFName + " at " + time.Now().Format("2006-01-02 15:04:05")
	fn := fmt.Sprintf("%s.%s%s", n, randomStr(8), e)
	fn = path.Join(self.output, fn)
	if !c.Subset(font.file, font.index, fn, n, dest, str) {
		printLog(self.lcb, logError, `Failed to subset font: "%s"(%s)[%d].`, font.matchedName, font.file, font.index)
		return false
	}
	return true
}

func (self *assProcessor) createFontsSubset() bool {
	err := os.RemoveAll(self.output)
	if !(err == nil || errors.Is(err, os.ErrNotExist)) {
		printLog(self.lcb, logError, "Failed to clean the output folder.")
		return false
	}
	if !self.reMap() {
		printLog(self.lcb, logError, "Failed to fonts reorganization.")
		return false
	}
	ok := 0
	l := len(self.m)
	wg := new(sync.WaitGroup)
	wg.Add(l)
	m := new(sync.Mutex)
	for _, item := range self.m {
		go func(_item *fontInfo) {
			_ok := self.createFontSubset(_item)
			if _ok {
				m.Lock()
				ok++
				m.Unlock()
			}
			wg.Done()
		}(item)
	}
	wg.Wait()
	return ok == l
}

func (self *assProcessor) replaceFontNameInAss() bool {
	ec := 0
	m := make(map[string]map[string]bool)
	for _, v := range self.m {
		if self.rename || len(v.oldNames) > 1 {
			for f, s := range self.subtitles {
				if m[f] == nil {
					m[f] = make(map[string]bool)
				}
				if !self.rename {
					v.newName = v.matchedName
				}
				for _, _v := range v.oldNames {
					n := regexp.QuoteMeta(_v)
					reg, _ := regexp.Compile(fmt.Sprintf(`(Style:[^,\r\n]+,|\\fn)(@?)%s([,\\\}])`, n))
					if reg.MatchString(s) {
						r := fmt.Sprintf("${1}${2}%s${3}", v.newName)
						s = reg.ReplaceAllString(s, r)
						m[f][v.matchedName] = true
						self.subtitles[f] = s
					}
				}
			}
		}
	}
	for f, s := range self.subtitles {
		if self.rename {
			comments := make([]string, 0)
			comments = append(comments, "[Script Info]")
			comments = append(comments, "; ----- Font subset begin -----")
			for k, _ := range m[f] {
				for _, v := range self.m {
					if v.matchedName == k {
						comments = append(comments, fmt.Sprintf("; Font subset: %s - %s", v.newName, k))
						break
					}
				}
			}
			if len(comments) > 2 {
				comments = append(comments, "")
				comments = append(comments, "; Processed by "+LibFName+" at "+time.Now().Format("2006-01-02 15:04:05"))
				comments = append(comments, "; -----  Font subset end  -----")
				comments = append(comments, "")
				r := "[Script Info]\n"
				_r := "\n"
				if strings.Contains(s, "[Script Info]\r\n") {
					r = "[Script Info]\r\n"
					_r = "\r\n"
				}
				s = strings.Replace(s, r, strings.Join(comments, _r), 1)
			}
		}
		_, n, _, _ := splitPath(f)
		fn := path.Join(self.output, n)
		ok := false
		if os.WriteFile(fn, []byte(s), os.ModePerm) == nil {
			ok = true
			self._files = append(self._files, fn)
		} else {
			ec++
		}
		if !ok {
			ec++
			printLog(self.lcb, logError, `Failed to write the new ass file: "%s".`, fn)
		}
	}
	return ec == 0
}

func (self *assProcessor) createFontCache(p string) *fontCache {
	_m, versions := self.getFontMeta(p)
	_fonts := make([][]string, len(_m))
	_types := make([][]string, len(_m))
	for k, v := range _m {
		_list := make([]string, 0, len(v[0]))
		for _k, _ := range v[0] {
			_list = append(_list, _k)
		}
		sort.Strings(_list)
		_fonts[k] = _list
		_list = make([]string, 0, len(v[1]))
		for _k, _ := range v[1] {
			_list = append(_list, _k)
		}
		sort.Strings(_list)
		_types[k] = _list
	}
	if len(_fonts) > 0 {
		var size, mtime int64
		if fi, err := os.Stat(p); err == nil {
			size = fi.Size()
			mtime = fi.ModTime().UnixNano()
		}
		return &fontCache{
			File:     p,
			Fonts:    _fonts,
			Types:    _types,
			Versions: versions,
			Size:     size,
			Mtime:    mtime,
		}
	}
	return nil
}

func (self *assProcessor) createFontsCache(output string) []string {
	cache := make([]fontCache, 0)
	if !filepath.IsAbs(self._fonts) {
		self._fonts, _ = filepath.Abs(self._fonts)
	}
	self._fonts = filepath.Clean(self._fonts)

	// Load existing cache entries for incremental update
	existingMap := make(map[string]fontCache)
	if data, err := os.ReadFile(output); err == nil {
		oldList := make([]fontCache, 0)
		if json.Unmarshal(data, &oldList) == nil {
			for _, item := range oldList {
				existingMap[NormalizePathKey(item.File)] = item
			}
		}
	}

	fonts := findFonts(self._fonts)
	l := len(fonts)
	toParse := make([]string, 0, l)
	reused := 0
	for _, fpath := range fonts {
		if old, ok := existingMap[NormalizePathKey(fpath)]; ok && old.Size > 0 && len(old.Fonts) > 0 && len(old.Versions) == len(old.Fonts) {
			if fi, err := os.Stat(fpath); err == nil && fi.Size() == old.Size && fi.ModTime().UnixNano() == old.Mtime {
				old.File = fpath
				cache = append(cache, old)
				reused++
				continue
			}
		}
		toParse = append(toParse, fpath)
	}

	ok := reused
	parsed := 0
	el := make([]string, 0)
	if reused > 0 {
		printLog(self.lcb, logInfo, "Incremental cache: reused %d unchanged font(s), scanning %d new/modified font(s).", reused, len(toParse))
	}

	if len(toParse) > 0 {
		workers := self.workers
		if workers <= 0 {
			workers = 12
		}
		if workers > 64 {
			workers = 64
		}
		if workers > len(toParse) {
			workers = len(toParse)
		}

		jobs := make(chan string, len(toParse))
		for _, item := range toParse {
			jobs <- item
		}
		close(jobs)

		var mu sync.Mutex
		var wg sync.WaitGroup
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			go func() {
				defer wg.Done()
				for item := range jobs {
					c := self.createFontCache(item)
					mu.Lock()
					if c != nil {
						ok++
						parsed++
						cache = append(cache, *c)
						printLog(self.lcb, logProgress, "Cache font (%d/%d) done.", ok, l)
					} else {
						el = append(el, item)
					}
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
	}

	sort.Slice(cache, func(i, j int) bool {
		return cache[i].File < cache[j].File
	})

	if len(cache) > 0 {
		data, _ := json.Marshal(cache)
		d, _, _, _ := splitPath(output)
		_ = os.MkdirAll(d, os.ModePerm)
		if os.WriteFile(output, data, os.ModePerm) != nil {
			printLog(self.lcb, logError, `Failed to write cache file: "%s"`, output)
		} else {
			printLog(self.lcb, logProgress, "Cache saved: %d font(s) (reused: %d, parsed: %d, failed: %d).", len(cache), reused, parsed, len(el))
		}
	} else {
		_ = os.Remove(output)
	}
	return el
}

func (self *assProcessor) copyFontsFromCache() bool {
	ec := 0
	if self.parse() {
		i := 0
		self.matchFonts()
		self.reMap()
		l := len(self.m)
		for k, v := range self.m {
			if v.file != "" {
				_, fn, _, _ := splitPath(v.file)
				fn = path.Join(self.output, fn)
				if copyFile(v.file, fn) == nil {
					i++
					printLog(self.lcb, logProgress, "Copy (%d/%d) done.", i, l)
				}
			} else {
				ec++
				printLog(self.lcb, logError, `Missing the font: "%s".`, k)
			}
		}
	}
	return ec == 0
}

func (self *assProcessor) loadCache(ccs []string) {
	if len(ccs) > 0 {
		for _, p := range ccs {
			if data, err := os.ReadFile(p); err == nil {
				cache := make([]fontCache, 0)
				if json.Unmarshal(data, &cache) == nil {
					for _, v := range cache {
						list := make([][]map[string]bool, 0)
						l := len(v.Fonts)
						for i := 0; i < l; i++ {
							m := make([]map[string]bool, 2)
							for _, n := range v.Fonts[i] {
								if m[0] == nil {
									m[0] = make(map[string]bool)
								}
								m[0][n] = true
							}
							for _, f := range v.Types[i] {
								if m[1] == nil {
									m[1] = make(map[string]bool)
								}
								m[1][f] = true
							}
							list = append(list, m)
						}
						self.cache = append(self.cache, cacheInfo{
							File:     v.File,
							Names:    list,
							Versions: v.Versions,
							Mtime:    v.Mtime,
						})
					}
				}
			}
		}
	}
}

func (self *assProcessor) matchCache(k, o string, b bool) (string, int, string) {
	_count := 0
	_k := strings.Split(k, "^")
	candidates := make([]fontCandidate, 0)
	for _, v := range self.cache {
		isOTF := strings.EqualFold(filepath.Ext(v.File), ".otf")
		for q, list := range v.Names {
			if n := self.matchFontName(list, _k, b); n != "" {
				ver := ""
				if q < len(v.Versions) {
					ver = v.Versions[q]
				}
				candidates = append(candidates, fontCandidate{
					file:    v.File,
					index:   q,
					name:    n,
					version: ver,
					mtime:   v.Mtime,
					isOTF:   isOTF,
				})
			}
		}
	}
	sortFontCandidates(candidates)
	for _, cand := range candidates {
		if _, err := os.Stat(cand.file); err != nil {
			continue
		}
		if self.check {
			names := self.getFontName(cand.file)
			if len(names) > 0 {
				_count++
				f := new(fontInfo)
				f.matchedName = cand.name
				f.file = cand.file
				f.index = cand.index
				f.runes = self.m[o].runes
				f.fileRunes = self.m[o].fileRunes
				if !self.checkFontMissing(f, _count, true) && self.strict {
					continue
				}
			} else {
				continue
			}
		}
		return cand.file, cand.index, cand.name
	}
	return "", -1, ""
}
