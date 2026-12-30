package parser

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
)

const SchemaVersion = "v1"

// KnownCaps lists Blood's documented host capabilities from anomalyco/blood/docs/guide/packages.md.
var KnownCaps = map[string]bool{
	"Fs":        true,
	"Net":       true,
	"Process":   true,
	"Env":       true,
	"Stdio":     true,
	"Tty":       true,
	"Clock":     true,
	"Random":    true,
	"Db":        true,
	"Scheduler": true,
}

type ParsedPackage struct {
	Name          string             `json:"name"`
	Version       string             `json:"version,omitempty"`
	License       string             `json:"license,omitempty"`
	Entry         string             `json:"entry,omitempty"`
	Src           string             `json:"src,omitempty"`
	Description   string             `json:"description,omitempty"`
	DocWarnings   []string           `json:"doc_warnings"`
	CapsMode      model.CapsMode     `json:"caps_mode"`
	Caps          []string           `json:"caps"`
	TestCaps      []string           `json:"test_caps"`
	Deps          []model.Dependency `json:"deps"`
	TestDeps      []model.Dependency `json:"test_deps"`
	Grants        []model.Grant      `json:"grants"`
	Unloaded      []string           `json:"unloaded"`
	FFI           model.FFISummary   `json:"ffi"`
	SHA256        string             `json:"sha256"`
	SchemaVersion string             `json:"schema_version"`
	Status        model.ParseStatus  `json:"status"`
	Error         string             `json:"error,omitempty"`
}

type ParsedWorkspace struct {
	Members []string `json:"members"`
	SHA256  string   `json:"sha256"`
	Error   string   `json:"error,omitempty"`
}

func sha256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ExtractLeadingDoc extracts consecutive `///` comments above the top-level Package/Workspace block.
func ExtractLeadingDoc(raw string) (description string, warnings []string) {
	warnings = []string{}
	var lines []string
	for _, line := range strings.Split(raw, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" {
			if len(lines) > 0 {
				lines = append(lines, "")
			}
			continue
		}
		if strings.HasPrefix(trim, "///") {
			docLine := strings.TrimSpace(strings.TrimPrefix(trim, "///"))
			lines = append(lines, docLine)
			continue
		}
		if strings.HasPrefix(trim, "//") {
			continue
		}
		break
	}
	if len(lines) == 0 {
		return "", warnings
	}
	// Group paragraphs separated by blank lines.
	var paragraphs []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			paragraphs = append(paragraphs, strings.Join(cur, " "))
			cur = nil
		}
	}
	for _, l := range lines {
		if l == "" {
			flush()
		} else {
			cur = append(cur, l)
		}
	}
	flush()

	var descParts []string
	for _, p := range paragraphs {
		lower := strings.ToLower(p)
		if strings.Contains(lower, "unaudited") || strings.Contains(lower, "do not use in production") {
			warnings = append(warnings, p)
			continue
		}
		descParts = append(descParts, p)
	}
	if len(descParts) > 0 {
		description = descParts[0]
	} else if len(paragraphs) > 0 {
		description = paragraphs[0]
	}
	// Trim excessively long summaries gently.
	if len(description) > 500 {
		description = description[:497] + "..."
	}
	return description, warnings
}

// Lexer
type tokKind int

const (
	tokEOF tokKind = iota
	tokIdent
	tokString
	tokNumber
	tokDot
	tokColon
	tokComma
	tokLBrace
	tokRBrace
	tokLBracket
	tokRBracket
	tokEq
	tokOther
)

type token struct {
	kind tokKind
	val  string
	line int
}

func lex(src string) ([]token, error) {
	var out []token
	i := 0
	line := 1
	n := len(src)
	for i < n {
		c := src[i]
		if c == '\n' {
			line++
			i++
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' {
			i++
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '/' {
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			closed := false
			for i+1 < n {
				if src[i] == '\n' {
					line++
				}
				if src[i] == '*' && src[i+1] == '/' {
					i += 2
					closed = true
					break
				}
				i++
			}
			if !closed {
				return out, fmt.Errorf("unterminated block comment at line %d", line)
			}
			continue
		}
		switch c {
		case '.':
			out = append(out, token{kind: tokDot, val: ".", line: line})
			i++
		case ':':
			out = append(out, token{kind: tokColon, val: ":", line: line})
			i++
		case ',':
			out = append(out, token{kind: tokComma, val: ",", line: line})
			i++
		case '{':
			out = append(out, token{kind: tokLBrace, val: "{", line: line})
			i++
		case '}':
			out = append(out, token{kind: tokRBrace, val: "}", line: line})
			i++
		case '[':
			out = append(out, token{kind: tokLBracket, val: "[", line: line})
			i++
		case ']':
			out = append(out, token{kind: tokRBracket, val: "]", line: line})
			i++
		case '=':
			out = append(out, token{kind: tokEq, val: "=", line: line})
			i++
		case '"':
			startLine := line
			i++
			var sb strings.Builder
			closed := false
			for i < n {
				ch := src[i]
				if ch == '\\' && i+1 < n {
					next := src[i+1]
					switch next {
					case 'n':
						sb.WriteByte('\n')
					case 't':
						sb.WriteByte('\t')
					case 'r':
						sb.WriteByte('\r')
					case '"':
						sb.WriteByte('"')
					case '\\':
						sb.WriteByte('\\')
					default:
						sb.WriteByte(next)
					}
					i += 2
					continue
				}
				if ch == '"' {
					i++
					closed = true
					break
				}
				if ch == '\n' {
					line++
				}
				sb.WriteByte(ch)
				i++
			}
			if !closed {
				return out, fmt.Errorf("unterminated string literal at line %d", startLine)
			}
			out = append(out, token{kind: tokString, val: sb.String(), line: startLine})
		default:
			r := rune(c)
			if unicode.IsLetter(r) || c == '_' {
				start := i
				for i < n {
					ch := src[i]
					if unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch)) || ch == '_' || ch == '-' {
						i++
					} else {
						break
					}
				}
				out = append(out, token{kind: tokIdent, val: src[start:i], line: line})
			} else if unicode.IsDigit(r) {
				start := i
				for i < n && (unicode.IsDigit(rune(src[i])) || src[i] == '.' || src[i] == '_') {
					i++
				}
				out = append(out, token{kind: tokNumber, val: src[start:i], line: line})
			} else {
				out = append(out, token{kind: tokOther, val: string(c), line: line})
				i++
			}
		}
	}
	return out, nil
}

// Generic AST node for Blood manifest values.
type valueNode struct {
	kind   string // string | enum | bool | number | array | struct
	str    string
	typeNm string // struct or enum variant name (e.g. "Package", "Dep", "Ffi", "Some", "Git", "Blood")
	fields map[string]valueNode
	items  []valueNode
}

type pState struct {
	toks []token
	pos  int
}

func (p *pState) peek() token {
	if p.pos >= len(p.toks) {
		return token{kind: tokEOF}
	}
	return p.toks[p.pos]
}

func (p *pState) next() token {
	t := p.peek()
	if p.pos < len(p.toks) {
		p.pos++
	}
	return t
}

func (p *pState) parseValue() (valueNode, error) {
	t := p.peek()
	switch t.kind {
	case tokString:
		p.next()
		return valueNode{kind: "string", str: t.val}, nil
	case tokNumber:
		p.next()
		return valueNode{kind: "number", str: t.val}, nil
	case tokDot:
		p.next()
		nameTok := p.next()
		if nameTok.kind != tokIdent {
			return valueNode{}, fmt.Errorf("expected enum variant name after '.' at line %d", t.line)
		}
		node := valueNode{kind: "enum", typeNm: nameTok.val}
		if p.peek().kind == tokLBrace {
			fields, err := p.parseStructBody()
			if err != nil {
				return valueNode{}, err
			}
			node.fields = fields
		}
		return node, nil
	case tokIdent:
		p.next()
		if t.val == "true" || t.val == "false" {
			return valueNode{kind: "bool", str: t.val}, nil
		}
		if p.peek().kind == tokLBrace {
			fields, err := p.parseStructBody()
			if err != nil {
				return valueNode{}, err
			}
			return valueNode{kind: "struct", typeNm: t.val, fields: fields}, nil
		}
		return valueNode{kind: "enum", typeNm: t.val}, nil
	case tokLBrace:
		fields, err := p.parseStructBody()
		if err != nil {
			return valueNode{}, err
		}
		return valueNode{kind: "struct", fields: fields}, nil
	case tokLBracket:
		p.next()
		var items []valueNode
		for {
			for p.peek().kind == tokComma {
				p.next()
			}
			if p.peek().kind == tokRBracket {
				p.next()
				return valueNode{kind: "array", items: items}, nil
			}
			if p.peek().kind == tokEOF {
				return valueNode{}, fmt.Errorf("unterminated array starting at line %d", t.line)
			}
			val, err := p.parseValue()
			if err != nil {
				return valueNode{}, err
			}
			items = append(items, val)
		}
	default:
		return valueNode{}, fmt.Errorf("unexpected token %q at line %d", t.val, t.line)
	}
}

func (p *pState) parseStructBody() (map[string]valueNode, error) {
	openTok := p.next()
	if openTok.kind != tokLBrace {
		return nil, fmt.Errorf("expected '{' at line %d", openTok.line)
	}
	fields := map[string]valueNode{}
	for {
		for p.peek().kind == tokComma {
			p.next()
		}
		if p.peek().kind == tokRBrace {
			p.next()
			return fields, nil
		}
		if p.peek().kind == tokEOF {
			return nil, fmt.Errorf("unterminated '{' starting at line %d", openTok.line)
		}
		keyTok := p.next()
		if keyTok.kind != tokIdent && keyTok.kind != tokString {
			return nil, fmt.Errorf("expected field name at line %d, got %q", keyTok.line, keyTok.val)
		}
		sep := p.peek()
		if sep.kind != tokColon && sep.kind != tokEq {
			return nil, fmt.Errorf("expected ':' or '=' after field %q at line %d", keyTok.val, keyTok.line)
		}
		p.next()
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		fields[keyTok.val] = val
	}
}

// ParsePackage parses a Blood package.blood manifest and always preserves SHA256 and doc comments.
func ParsePackage(raw string) ParsedPackage {
	desc, warnings := ExtractLeadingDoc(raw)
	res := ParsedPackage{
		Description:   desc,
		DocWarnings:   warnings,
		CapsMode:      model.CapsParseFailed,
		Caps:          []string{},
		TestCaps:      []string{},
		Deps:          []model.Dependency{},
		TestDeps:      []model.Dependency{},
		Grants:        []model.Grant{},
		Unloaded:      []string{},
		FFI:           model.FFISummary{},
		SHA256:        sha256Hex(raw),
		SchemaVersion: SchemaVersion,
		Status:        model.ParseFailed,
	}

	toks, err := lex(raw)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if len(toks) == 0 {
		res.Error = "empty manifest"
		return res
	}

	p := &pState{toks: toks}
	var rootFields map[string]valueNode

	// Variant 1 (official anomalyco/blood): `Package { name: "..." ... }`
	// Variant 2 (alternate community draft): `package = { name = "..." ... }`
	if p.peek().kind == tokIdent && p.peek().val == "Package" {
		p.next()
		fields, err := p.parseStructBody()
		if err != nil {
			res.Error = err.Error()
			return res
		}
		rootFields = fields
	} else if p.peek().kind == tokIdent && strings.EqualFold(p.peek().val, "package") {
		p.next()
		if p.peek().kind == tokEq || p.peek().kind == tokColon {
			p.next()
		}
		fields, err := p.parseStructBody()
		if err != nil {
			res.Error = err.Error()
			return res
		}
		rootFields = fields
	} else {
		res.Error = fmt.Sprintf("expected Package block, got %q", p.peek().val)
		return res
	}

	partial := false
	res.Name = getString(rootFields, "name")
	res.Version = getString(rootFields, "version")
	res.License = getString(rootFields, "license")
	res.Entry = getString(rootFields, "entry")
	res.Src = getString(rootFields, "src")
	if manifestDesc := getString(rootFields, "description"); manifestDesc != "" {
		res.Description = manifestDesc
	}
	if res.Name == "" {
		partial = true
		res.Error = "missing required 'name' field"
	}

	// Tri-state caps extraction (grounded in docs/guide/packages.md!)
	if capsNode, ok := rootFields["caps"]; ok {
		caps, okArr := extractCaps(capsNode)
		if !okArr {
			res.CapsMode = model.CapsParseFailed
			partial = true
		} else if len(caps) == 0 {
			res.CapsMode = model.CapsEmpty
			res.Caps = []string{}
		} else {
			res.CapsMode = model.CapsExplicitList
			res.Caps = caps
		}
	} else {
		res.CapsMode = model.CapsOmitted
		res.Caps = []string{}
	}

	if tcNode, ok := rootFields["test_caps"]; ok {
		if tc, okArr := extractCaps(tcNode); okArr {
			res.TestCaps = tc
		} else {
			partial = true
		}
	}

	if unNode, ok := rootFields["unloaded"]; ok {
		res.Unloaded = extractStringSlice(unNode)
	}

	if depsNode, ok := rootFields["deps"]; ok && depsNode.kind == "array" {
		res.Deps = parseDeps(depsNode.items, "runtime")
	}
	if tdepsNode, ok := rootFields["test_deps"]; ok && tdepsNode.kind == "array" {
		res.TestDeps = parseDeps(tdepsNode.items, "test")
	}
	if grantsNode, ok := rootFields["grants"]; ok && grantsNode.kind == "array" {
		res.Grants = parseGrants(grantsNode.items)
	}
	if ffiNode, ok := rootFields["ffi"]; ok {
		res.FFI = parseFFI(ffiNode)
	}

	// Check trailing garbage gently.
	if p.peek().kind != tokEOF {
		partial = true
		if res.Error == "" {
			res.Error = fmt.Sprintf("trailing tokens starting at line %d (%q)", p.peek().line, p.peek().val)
		}
	}

	if partial {
		res.Status = model.ParsePartial
	} else {
		res.Status = model.ParseOK
	}
	return res
}

// ParseWorkspace parses a Blood workspace.blood manifest.
func ParseWorkspace(raw string) ParsedWorkspace {
	res := ParsedWorkspace{Members: []string{}, SHA256: sha256Hex(raw)}
	toks, err := lex(raw)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	p := &pState{toks: toks}
	if p.peek().kind != tokIdent || p.peek().val != "Workspace" {
		res.Error = "expected Workspace block"
		return res
	}
	p.next()
	fields, err := p.parseStructBody()
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if m, ok := fields["members"]; ok {
		res.Members = extractStringSlice(m)
	}
	return res
}

func getString(fields map[string]valueNode, key string) string {
	v, ok := fields[key]
	if !ok {
		return ""
	}
	if v.kind == "string" {
		return v.str
	}
	return ""
}

func extractStringSlice(n valueNode) []string {
	if n.kind != "array" {
		return []string{}
	}
	out := make([]string, 0, len(n.items))
	for _, it := range n.items {
		if it.kind == "string" {
			out = append(out, it.str)
		}
	}
	return out
}

func extractCaps(n valueNode) ([]string, bool) {
	if n.kind != "array" {
		return nil, false
	}
	seen := map[string]bool{}
	out := []string{}
	for _, it := range n.items {
		var name string
		switch it.kind {
		case "enum":
			name = it.typeNm
		case "string":
			name = it.str
		default:
			return nil, false
		}
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out, true
}

func parseDeps(items []valueNode, scope string) []model.Dependency {
	out := make([]model.Dependency, 0, len(items))
	for _, it := range items {
		if it.kind != "struct" {
			continue
		}
		dep := model.Dependency{
			DepName:     getString(it.fields, "name"),
			Scope:       scope,
			SourceKind:  "workspace",
			CapsMode:    model.CapsOmitted,
			GrantedCaps: []string{},
		}
		if cn, ok := it.fields["caps"]; ok {
			if caps, okArr := extractCaps(cn); okArr {
				dep.GrantedCaps = caps
				if len(caps) == 0 {
					dep.CapsMode = model.CapsEmpty
				} else {
					dep.CapsMode = model.CapsExplicitList
				}
			} else {
				dep.CapsMode = model.CapsParseFailed
			}
		}
		if sn, ok := it.fields["source"]; ok {
			switch sn.typeNm {
			case "Blood":
				dep.SourceKind = "blood"
			case "Path":
				dep.SourceKind = "path"
				dep.DepSubpath = getString(sn.fields, "path")
			case "Git":
				dep.SourceKind = "git"
				dep.DepURL = getString(sn.fields, "url")
				dep.DepSubpath = getString(sn.fields, "path")
				for _, rk := range []string{"rev", "tag", "branch"} {
					if rv := getString(sn.fields, rk); rv != "" {
						dep.DepRef = rv
						break
					}
				}
			default:
				dep.SourceKind = "unknown"
			}
		}
		out = append(out, dep)
	}
	return out
}

func parseGrants(items []valueNode) []model.Grant {
	out := make([]model.Grant, 0, len(items))
	for _, it := range items {
		if it.kind != "struct" {
			continue
		}
		g := model.Grant{
			Via:  []string{},
			Caps: []string{},
		}
		if vn, ok := it.fields["via"]; ok {
			g.Via = extractStringSlice(vn)
		}
		if cn, ok := it.fields["caps"]; ok {
			if caps, okArr := extractCaps(cn); okArr {
				g.Caps = caps
			}
		}
		if af, ok := it.fields["allow_ffi"]; ok && af.kind == "bool" {
			g.AllowFFI = af.str == "true"
		}
		if ac, ok := it.fields["allow_callbacks"]; ok && ac.kind == "bool" {
			g.AllowCallbacks = ac.str == "true"
		}
		out = append(out, g)
	}
	return out
}

func parseFFI(n valueNode) model.FFISummary {
	var sum model.FFISummary
	if n.kind == "enum" && n.typeNm == "None" {
		return sum
	}
	var ffiFields map[string]valueNode
	if n.kind == "enum" && n.typeNm == "Some" {
		if val, ok := n.fields["value"]; ok && val.kind == "struct" {
			ffiFields = val.fields
		}
	} else if n.kind == "struct" {
		ffiFields = n.fields
	}
	if ffiFields == nil {
		return sum
	}
	sum.Enabled = true
	if sym, ok := ffiFields["symbols"]; ok {
		sum.Symbols = extractStringSlice(sym)
	}
	srcSet := map[string]bool{}
	libSet := map[string]bool{}
	fwSet := map[string]bool{}
	for _, plat := range []string{"common", "macos", "linux", "windows", "android", "wasm"} {
		pn, ok := ffiFields[plat]
		if !ok || pn.kind != "struct" {
			continue
		}
		if plat != "common" {
			sum.Platforms = append(sum.Platforms, plat)
		}
		for _, s := range extractStringSlice(pn.fields["c_sources"]) {
			if !srcSet[s] {
				srcSet[s] = true
				sum.CSources = append(sum.CSources, s)
			}
		}
		for _, l := range extractStringSlice(pn.fields["libs"]) {
			if !libSet[l] {
				libSet[l] = true
				sum.Libs = append(sum.Libs, l)
			}
		}
		for _, fw := range extractStringSlice(pn.fields["frameworks"]) {
			if !fwSet[fw] {
				fwSet[fw] = true
				sum.Frameworks = append(sum.Frameworks, fw)
			}
		}
	}
	slices.Sort(sum.Platforms)
	slices.Sort(sum.CSources)
	slices.Sort(sum.Libs)
	slices.Sort(sum.Frameworks)
	return sum
}
