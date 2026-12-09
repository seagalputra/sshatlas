package ssh

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const defaultIndent = "    "

type configLines struct {
	path  string
	lines []string
	eol   string
	mode  fs.FileMode
}

type blockRange struct {
	start int
	end   int
}

type headerField struct {
	raw   string
	value string
}

func addHost(path string, in HostInput) error {
	c, err := readConfigLines(path, true)
	if err != nil {
		return err
	}

	if len(c.lines) > 0 && c.lines[len(c.lines)-1] != "" {
		c.lines = append(c.lines, "")
	}
	c.lines = append(c.lines, "Host "+in.Alias)
	for _, opt := range in.options() {
		c.lines = append(c.lines, defaultIndent+opt.Key+" "+formatValue(opt.Value))
	}
	return c.save()
}

func updateHost(path, alias string, in HostInput) error {
	c, err := readConfigLines(path, false)
	if err != nil {
		return err
	}
	b, err := findHostBlock(c.lines, alias)
	if err != nil {
		return err
	}

	if in.Alias != alias {
		line, _, err := rewriteAliasHeader(c.lines[b.start], alias, in.Alias)
		if err != nil {
			return err
		}
		c.lines[b.start] = line
	}

	indent := optionIndent(c.lines, b)
	fields := []struct {
		key   string
		value string
	}{
		{
			key:   "HostName",
			value: in.HostName,
		},
		{
			key:   "User",
			value: in.User,
		},
		{
			key:   "Port",
			value: in.Port,
		},
	}
	for _, f := range fields {
		c.lines = setOption(c.lines, in.Alias, f.key, f.value, indent)
	}
	return c.save()
}

func deleteHost(path, alias string) error {
	c, err := readConfigLines(path, false)
	if err != nil {
		return err
	}
	b, err := findHostBlock(c.lines, alias)
	if err != nil {
		return err
	}

	line, remaining, err := rewriteAliasHeader(c.lines[b.start], alias, "")
	if err != nil {
		return err
	}
	if remaining > 0 {
		c.lines[b.start] = line
		return c.save()
	}

	end := lastDirective(c.lines, b) + 1
	c.lines = removeBlock(c.lines, b.start, end)
	return c.save()
}

func readConfigLines(path string, allowMissing bool) (*configLines, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("resolve config path: %w", err)
		}
		resolved = path
	}

	info, err := os.Stat(resolved)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("stat config: %w", err)
		}
		if !allowMissing {
			return nil, fmt.Errorf("read config: %w", err)
		}
		return &configLines{
			path: resolved,
			eol:  "\n",
			mode: 0o600,
		}, nil
	}
	if info.IsDir() {
		return nil, fmt.Errorf("config path is a directory: %s", resolved)
	}

	data, err := os.ReadFile(resolved)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	lines, eol := decodeLines(data)
	return &configLines{
		path:  resolved,
		lines: lines,
		eol:   eol,
		mode:  info.Mode().Perm(),
	}, nil
}

func (c *configLines) save() error {
	return writeAtomic(c.path, encodeLines(c.lines, c.eol), c.mode)
}

func decodeLines(data []byte) ([]string, string) {
	eol := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		eol = "\r\n"
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if text == "" {
		return nil, eol
	}
	lines := strings.Split(text, "\n")
	if strings.HasSuffix(text, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines, eol
}

func encodeLines(lines []string, eol string) []byte {
	if len(lines) == 0 {
		return nil
	}
	return []byte(strings.Join(lines, eol) + eol)
}

func writeAtomic(path string, data []byte, mode fs.FileMode) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".sshatlas-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmp := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmp)
		}
	}()

	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := f.Chmod(mode.Perm()); err != nil {
		_ = f.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	cleanup = false
	return nil
}

func findHostBlock(lines []string, alias string) (blockRange, error) {
	for i := 0; i < len(lines); i++ {
		key, rest, ok := parseDirective(lines[i])
		if !ok || !strings.EqualFold(key, "Host") {
			continue
		}

		end := len(lines)
		for j := i + 1; j < len(lines); j++ {
			next, _, ok := parseDirective(lines[j])
			if ok && (strings.EqualFold(next, "Host") || strings.EqualFold(next, "Match")) {
				end = j
				break
			}
		}

		if slices.Contains(splitFields(rest), alias) {
			return blockRange{
				start: i,
				end:   end,
			}, nil
		}
		i = end - 1
	}
	return blockRange{}, fmt.Errorf("%w: %s", ErrHostNotFound, alias)
}

func setOption(lines []string, alias, key, value, indent string) []string {
	b, err := findHostBlock(lines, alias)
	if err != nil {
		return lines
	}

	for i := b.start + 1; i < b.end; i++ {
		k, _, ok := parseDirective(lines[i])
		if !ok || !strings.EqualFold(k, key) {
			continue
		}
		if value == "" {
			return append(lines[:i], lines[i+1:]...)
		}
		lines[i] = rewriteOption(lines[i], value)
		return lines
	}
	if value == "" {
		return lines
	}

	at := lastDirective(lines, b) + 1
	line := indent + key + " " + formatValue(value)
	lines = append(lines, "")
	copy(lines[at+1:], lines[at:])
	lines[at] = line
	return lines
}

func optionIndent(lines []string, b blockRange) string {
	for i := b.start + 1; i < b.end; i++ {
		if _, _, ok := parseDirective(lines[i]); !ok {
			continue
		}
		if indent := leadingWhitespace(lines[i]); indent != "" {
			return indent
		}
	}
	return defaultIndent
}

func lastDirective(lines []string, b blockRange) int {
	last := b.start
	for i := b.start + 1; i < b.end; i++ {
		if _, _, ok := parseDirective(lines[i]); ok {
			last = i
		}
	}
	return last
}

func rewriteOption(line, value string) string {
	base := stripInlineComment(line)
	suffix := line[len(base):]
	indent := leadingWhitespace(base)
	rest := base[len(indent):]
	key := rest
	if i := strings.IndexAny(rest, " \t="); i >= 0 {
		key = rest[:i]
	}
	return indent + key + " " + formatValue(value) + suffix
}

func rewriteAliasHeader(line, oldAlias, newAlias string) (string, int, error) {
	base := stripInlineComment(line)
	suffix := line[len(base):]

	indent := leadingWhitespace(base)
	rest := base[len(indent):]
	keyEnd := strings.IndexAny(rest, " \t=")
	if keyEnd < 0 {
		return "", 0, fmt.Errorf("%w: malformed Host line", ErrInvalidInput)
	}
	key := rest[:keyEnd]
	fieldsText := strings.TrimLeft(rest[keyEnd:], " \t")
	fieldsText = strings.TrimPrefix(fieldsText, "=")
	fields := scanHeaderFields(fieldsText)

	index := -1
	for i, f := range fields {
		if f.value == oldAlias {
			index = i
			break
		}
	}
	if index < 0 {
		return "", 0, fmt.Errorf("%w: %s", ErrHostNotFound, oldAlias)
	}

	remaining := make([]string, 0, len(fields))
	for i, f := range fields {
		switch {
		case i == index && newAlias == "":
			continue
		case i == index:
			remaining = append(remaining, newAlias)
		default:
			remaining = append(remaining, f.raw)
		}
	}
	if len(remaining) == 0 {
		return "", 0, nil
	}
	return indent + key + " " + strings.Join(remaining, " ") + suffix, len(remaining), nil
}

func scanHeaderFields(s string) []headerField {
	fields := make([]headerField, 0, 4)
	for i := 0; i < len(s); {
		for i < len(s) && isHeaderSeparator(s[i]) {
			i++
		}
		if i >= len(s) {
			break
		}

		start := i
		inQuote := false
		escaped := false
		for i < len(s) {
			c := s[i]
			switch {
			case escaped:
				escaped = false
			case inQuote && c == '\\':
				escaped = true
			case c == '"':
				inQuote = !inQuote
			case !inQuote && isHeaderSeparator(c):
				goto tokenDone
			}
			i++
		}
	tokenDone:
		raw := s[start:i]
		fields = append(fields, headerField{
			raw:   raw,
			value: unquote(raw),
		})
	}
	return fields
}

func isHeaderSeparator(c byte) bool {
	return c == ' ' || c == '\t'
}

func leadingWhitespace(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return s[:i]
}

func removeBlock(lines []string, start, end int) []string {
	out := append([]string{}, lines[:start]...)
	out = append(out, lines[end:]...)

	for start > 0 && start < len(out) && out[start-1] == "" && out[start] == "" {
		out = append(out[:start], out[start+1:]...)
	}
	if start >= len(out) {
		for len(out) > 0 && out[len(out)-1] == "" {
			out = out[:len(out)-1]
		}
	}
	if start == 0 {
		for len(out) > 0 && out[0] == "" {
			out = out[1:]
		}
	}
	return out
}

func formatValue(value string) string {
	if value == "" {
		return `""`
	}
	if strings.ContainsAny(value, " \t#\"\\") {
		return strconv.Quote(value)
	}
	return value
}
