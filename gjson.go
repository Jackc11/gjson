package gjson

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"unicode"
)

type array []any
type dict map[string]any

var keyWords = map[string]any{
	"true":  true,
	"false": false,
	"null":  nil,
}

type JsonParser struct {
	src        []byte
	currentPos int
}

func CreateJsonParserFromSrc(src string) *JsonParser {
	return &JsonParser{src: []byte(src), currentPos: 0}
}

func CreateJsonParserFromFile(filename string) (*JsonParser, error) {
	srcData, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	p := CreateJsonParserFromSrc(string(srcData))
	return p, nil
}

func (p *JsonParser) parse() (any, error) {
	err := p.skipWhitespaceAndComments()
	if err != nil {
		return nil, err
	}
	c := p.current()
	switch c {
	case '{':
		return p.handleDict()
	case '[':
		return p.handleArray()
	case '"':
		return p.handleString()
	default:
		if unicode.IsDigit(rune(c)) || c == '-' {
			return p.handleNumber()
		}
		keyWords, err := p.tryHandleKeyword()
		if err == nil {
			return keyWords, err
		}
		return nil, fmt.Errorf("Unexpected character '%c' at index '%d'", c, p.currentPos)
	}
}

func (p *JsonParser) handleString() (string, error) {
	err := p.consume('"', "Expected an opening quotation mark")
	if err != nil {
		return "", err
	}
	start := p.currentPos
	for p.current() != '"' {
		p.advance()
		if p.isAtEnd() || p.current() == '\n' {
			break
		}
	}

	end := p.currentPos
	err = p.consume('"', "Expected an closing quotation mark")
	if err != nil {
		return "", err
	}

	substr := p.src[start:end]
	return string(substr), nil
}

func (p *JsonParser) handleArray() (array, error) {
	var out array

	err := p.consume('[', "Expected an opening square bracket")
	if err != nil {
		return nil, err
	}

	for !p.tryConsume(']') {
		p.skipWhitespaceAndComments()
		value, err := p.parse()
		if err != nil {
			return nil, err
		}

		out = append(out, value)

		p.skipWhitespaceAndComments()
		if p.isAtEnd() || !p.tryConsume(',') {
			p.skipWhitespaceAndComments()
			p.consume(']', "Expected a closing square bracket")
			break
		}
	}

	return out, nil
}

func (p *JsonParser) handleDict() (dict, error) {
	out := make(dict)

	p.consume('{', "Expected an opening brace")
	for !p.tryConsume('}') {
		p.skipWhitespaceAndComments()
		key, err := p.handleString()
		if err != nil {
			return nil, err
		}
		p.consume(':', "Expected colon seperator between key and value")
		p.skipWhitespaceAndComments()
		value, err := p.parse()
		if err != nil {
			return nil, err
		}
		p.skipWhitespaceAndComments()

		out[key] = value

		if p.isAtEnd() || !p.tryConsume(',') {
			p.skipWhitespaceAndComments()
			p.consume('}', "Expected a closing brace")
			break
		}
	}

	return out, nil
}

func (p *JsonParser) handleNumber() (float64, error) {
	start := p.currentPos
	p.tryConsume('-')
	for unicode.IsDigit(rune(p.current())) && !p.isAtEnd() {
		p.advance()
	}
	if p.tryConsume('.') {
		for unicode.IsDigit(rune(p.current())) && !p.isAtEnd() {
			p.advance()
		}
	}

	return strconv.ParseFloat(string(p.src[start:p.currentPos]), 64)
}

func (p *JsonParser) tryHandleKeyword() (any, error) {
	for key, value := range keyWords {
		keyLen := len(key)
		end := p.currentPos + keyLen
		if end > len(p.src) {
			continue
		}

		if string(p.src[p.currentPos:p.currentPos+keyLen]) == key {
			p.currentPos += keyLen
			return value, nil
		}
	}

	return nil, errors.New("Value keyword not found")
}

func (p *JsonParser) peek() byte {
	if p.currentPos+1 >= len(p.src) {
		return 0
	}
	return p.src[p.currentPos+1]
}

func (p *JsonParser) skipWhitespaceAndComments() error {
	for !p.isAtEnd() {
		c := p.current()

		if unicode.IsSpace(rune(c)) {
			p.advance()
			continue
		}

		if c == '/' {
			next := p.peek()
			if next == '/' {
				p.advance()
				p.advance()
				for !p.isAtEnd() && p.current() != '\n' {
					p.advance()
				}
				continue
			}

			if next == '*' {
				p.advance()
				p.advance()
				closed := false
				for !p.isAtEnd() {
					if p.current() == '*' && p.peek() == '/' {
						p.advance()
						p.advance()
						closed = true
						break
					}
					p.advance()
				}
				if !closed {
					return errors.New("Unterminated block comment")
				}
				continue
			}
		}
		break
	}

	return nil
}

func (p *JsonParser) consume(c byte, msg string) error {
	if p.current() != c {
		return errors.New(msg)
	}
	p.advance()
	return nil
}

func (p *JsonParser) tryConsume(c byte) bool {
	if p.current() != c {
		return false
	}
	p.advance()
	return true
}

func (p *JsonParser) advance() byte {
	if p.isAtEnd() {
		return 0
	}
	p.currentPos += 1
	return p.current()
}

func (p *JsonParser) current() byte {
	if p.isAtEnd() {
		return 0
	}
	return p.src[p.currentPos]
}

func (p *JsonParser) isAtEnd() bool {
	return p.currentPos >= len(p.src)
}

// ============================
// Unmarshal and Marshal
// ============================
func assignValue(ast any, v reflect.Value) error {
	if ast == nil {
		v.Set(reflect.Zero(v.Type()))
		return nil
	}

	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		return assignValue(ast, v.Elem())
	}

	if v.Kind() == reflect.Interface {
		v.Set(reflect.ValueOf(ast))
		return nil
	}

	switch val := ast.(type) {
	case bool:
		if v.Kind() != reflect.Bool {
			return fmt.Errorf("cannot assign bool to %s", v.Type())
		}
		v.SetBool(val)

	case float64:
		switch {
		case v.CanFloat():
			v.SetFloat(val)
		case v.CanInt():
			v.SetInt(int64(val))
		case v.CanUint():
			v.SetUint(uint64(val))
		default:
			return fmt.Errorf("cannot assign number to %s", v.Type())
		}

	case string:
		if v.Kind() != reflect.String {
			return fmt.Errorf("cannot assign string to %s", v.Type())
		}
		v.SetString(val)

	case array:
		if v.Kind() != reflect.Slice {
			return fmt.Errorf("cannot assign array to %s", v.Type())
		}
		slice := reflect.MakeSlice(v.Type(), len(val), len(val))
		for i, elem := range val {
			if err := assignValue(elem, slice.Index(i)); err != nil {
				return err
			}
		}
		v.Set(slice)

	case dict:
		if v.Kind() == reflect.Map {
			if v.IsNil() {
				v.Set(reflect.MakeMap(v.Type()))
			}
			for k, mapVal := range val {
				elem := reflect.New(v.Type().Elem()).Elem()
				if err := assignValue(mapVal, elem); err != nil {
					return err
				}
				v.SetMapIndex(reflect.ValueOf(k), elem)
			}
			return nil
		}
		if v.Kind() != reflect.Struct {
			return fmt.Errorf("cannot assign object to %s", v.Type())
		}
		t := v.Type()
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}
			tag := field.Tag.Get("json")
			if tag == "-" {
				continue
			}
			key := field.Name
			if tag != "" {
				key = strings.Split(tag, ",")[0]
			}
			if rawVal, exists := val[key]; exists {
				if err := assignValue(rawVal, v.Field(i)); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (p *JsonParser) Unmarshal(target any) error {
	rv := reflect.ValueOf(target)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return errors.New("Target must be a non-nil pointer")
	}

	ast, err := p.parse()
	if err != nil {
		return err
	}
	return assignValue(ast, rv.Elem())
}

func formatObject(obj any, indentStep, depth int) string {
	indentStr := strings.Repeat(" ", depth*indentStep)
	childIndent := strings.Repeat(" ", (depth+1)*indentStep)

	switch v := obj.(type) {
	case nil:
		return "null"
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		return fmt.Sprintf("%q", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	case array:
		if len(v) == 0 {
			return "[]"
		}
		var sb strings.Builder
		sb.WriteString("[\n")
		for i, item := range v {
			sb.WriteString(childIndent)
			sb.WriteString(formatObject(item, indentStep, depth+1))
			if i < len(v)-1 {
				sb.WriteString(",")
			}
			sb.WriteString("\n")
		}
		sb.WriteString(indentStr + "]")
		return sb.String()
	case dict:
		if len(v) == 0 {
			return "{}"
		}
		var sb strings.Builder
		sb.WriteString("{\n")
		i := 0
		for k, val := range v {
			sb.WriteString(fmt.Sprintf("%s%q: %s", childIndent, k, formatObject(val, indentStep, depth+1)))
			if i < len(v)-1 {
				sb.WriteString(",")
			}
			sb.WriteString("\n")
			i++
		}
		sb.WriteString(indentStr + "}")
		return sb.String()
	default:
		return "null"
	}
}

func Marshal(v any, indent int) string {
	ast := toAST(reflect.ValueOf(v))
	return formatObject(ast, indent, 0)
}

func toAST(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		return toAST(v.Elem())
	}

	switch v.Kind() {
	case reflect.Bool:
		return v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(v.Uint())
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.String:
		return v.String()
	case reflect.Slice, reflect.Array:
		arr := make(array, v.Len())
		for i := 0; i < v.Len(); i++ {
			arr[i] = toAST(v.Index(i))
		}
		return arr
	case reflect.Map:
		d := make(dict)
		iter := v.MapRange()
		for iter.Next() {
			k := fmt.Sprintf("%v", iter.Key().Interface())
			d[k] = toAST(iter.Value())
		}
		return d
	case reflect.Struct:
		dict := make(dict)
		t := v.Type()
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}
			tag := field.Tag.Get("json")
			if tag == "-" {
				continue
			}
			key := field.Name
			if tag != "" {
				key = strings.Split(tag, ",")[0]
			}
			dict[key] = toAST(v.Field(i))
		}
		return dict
	default:
		return nil
	}
}
