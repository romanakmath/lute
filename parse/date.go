// Lute - 一款结构化的 Markdown 引擎，支持 Go 和 JavaScript
// Copyright (c) 2019-present, b3log.org
//
// Lute is licensed under Mulan PSL v2.
// You can use this software according to the terms and conditions of the Mulan PSL v2.
// You may obtain a copy of Mulan PSL v2 at:
//         http://license.coscl.org.cn/MulanPSL2
// THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND, EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT, MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
// See the Mulan PSL v2 for more details.

package parse

import (
	"bytes"
	"unicode"
	"unicode/utf8"

	"github.com/88250/lute/ast"
	"github.com/88250/lute/lex"
)

// date splits DD-MM-YYYY date tokens out of plain text nodes.
// Structural nodes (code, math, links, images, HTML, hashtags, closed #Tag#) are skipped.
func (t *Tree) date(node *ast.Node) {
	for child := node.FirstChild; nil != child; {
		next := child.Next
		switch child.Type {
		case ast.NodeText:
			t.date0(child)
		case ast.NodeEmphasis, ast.NodeStrong, ast.NodeStrikethrough, ast.NodeMark, ast.NodeSup, ast.NodeSub, ast.NodeUnderline:
			t.date(child)
		}
		child = next
	}
}

func (t *Tree) date0(node *ast.Node) {
	tokens := node.Tokens
	if len(tokens) < 10 || bytes.IndexByte(tokens, '-') < 0 {
		return
	}

	first := node
	cur := node
	cur.Tokens = nil
	pos := 0
	length := len(tokens)

	for i := 0; i < length; {
		if !lex.IsDigit(tokens[i]) {
			i++
			continue
		}

		if !isDateStartAllowed(first, tokens, i) {
			i++
			continue
		}

		end, ok := scanDateDMY(tokens, i)
		if !ok || !isDateEndAllowed(first, tokens, end) {
			i++
			continue
		}

		if i > pos {
			cur.Tokens = append(cur.Tokens, tokens[pos:i]...)
		}

		dateNode := &ast.Node{Type: ast.NodeDate, Tokens: tokens[i:end]}
		if len(cur.Tokens) > 0 {
			cur.InsertAfter(dateNode)
			nextText := &ast.Node{Type: ast.NodeText}
			dateNode.InsertAfter(nextText)
			cur = nextText
		} else {
			cur.InsertBefore(dateNode)
		}

		pos = end
		i = end
	}

	if pos < length {
		cur.Tokens = append(cur.Tokens, tokens[pos:]...)
	}

	if len(cur.Tokens) == 0 {
		cur.Unlink()
	}
}

func isDateStartAllowed(node *ast.Node, tokens []byte, idx int) bool {
	j := idx
	for j > 0 {
		if bytes.HasSuffix(tokens[:j], caretBytes) {
			j -= len(caretBytes)
			continue
		}
		r, _ := utf8.DecodeLastRune(tokens[:j])
		return isDateLeftBoundaryRune(r)
	}
	return isDateNodeStartAllowed(node)
}

func isDateEndAllowed(node *ast.Node, tokens []byte, idx int) bool {
	j := idx
	for j < len(tokens) {
		if bytes.HasPrefix(tokens[j:], caretBytes) {
			j += len(caretBytes)
			continue
		}
		r, size := utf8.DecodeRune(tokens[j:])
		if r == '.' {
			// Allow trailing sentence punctuation (e.g. "08-12-2026."), reject "08-12-2026.5".
			k := j + size
			for k < len(tokens) && bytes.HasPrefix(tokens[k:], caretBytes) {
				k += len(caretBytes)
			}
			if k < len(tokens) {
				next, _ := utf8.DecodeRune(tokens[k:])
				return !unicode.IsLetter(next) && !unicode.IsDigit(next)
			}
			return isDateNodeEndAllowed(node)
		}
		return isDateRightBoundaryRune(r)
	}
	return isDateNodeEndAllowed(node)
}

func isDateNodeStartAllowed(node *ast.Node) bool {
	for prev := node.Previous; nil != prev; prev = prev.Previous {
		switch prev.Type {
		case ast.NodeVditorCaret:
			continue
		case ast.NodeSoftBreak, ast.NodeHardBreak, ast.NodeBr,
			ast.NodeEmA6kOpenMarker, ast.NodeEmU8eOpenMarker,
			ast.NodeStrongA6kOpenMarker, ast.NodeStrongU8eOpenMarker,
			ast.NodeStrikethrough1OpenMarker, ast.NodeStrikethrough2OpenMarker,
			ast.NodeMark1OpenMarker, ast.NodeMark2OpenMarker,
			ast.NodeSupOpenMarker, ast.NodeSubOpenMarker,
			ast.NodeUnderlineOpenMarker:
			return true
		case ast.NodeText:
			j := len(prev.Tokens)
			for j > 0 {
				if bytes.HasSuffix(prev.Tokens[:j], caretBytes) {
					j -= len(caretBytes)
					continue
				}
				r, _ := utf8.DecodeLastRune(prev.Tokens[:j])
				return isDateLeftBoundaryRune(r)
			}
			continue
		default:
			return false
		}
	}
	return true
}

func isDateNodeEndAllowed(node *ast.Node) bool {
	for next := node.Next; nil != next; next = next.Next {
		switch next.Type {
		case ast.NodeVditorCaret:
			continue
		case ast.NodeSoftBreak, ast.NodeHardBreak, ast.NodeBr,
			ast.NodeEmA6kCloseMarker, ast.NodeEmU8eCloseMarker,
			ast.NodeStrongA6kCloseMarker, ast.NodeStrongU8eCloseMarker,
			ast.NodeStrikethrough1CloseMarker, ast.NodeStrikethrough2CloseMarker,
			ast.NodeMark1CloseMarker, ast.NodeMark2CloseMarker,
			ast.NodeSupCloseMarker, ast.NodeSubCloseMarker,
			ast.NodeUnderlineCloseMarker:
			return true
		case ast.NodeText:
			j := 0
			for j < len(next.Tokens) {
				if bytes.HasPrefix(next.Tokens[j:], caretBytes) {
					j += len(caretBytes)
					continue
				}
				r, _ := utf8.DecodeRune(next.Tokens[j:])
				return isDateRightBoundaryRune(r)
			}
			continue
		default:
			return false
		}
	}
	return true
}

func isDateLeftBoundaryRune(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' && r != '/' && r != '.'
}

func isDateRightBoundaryRune(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' && r != '/'
}

// scanDateDMY scans DD-MM-YYYY starting at start, allowing editor carets inside the token.
// Returns the byte offset immediately after the 4th year digit (trailing carets stay outside).
func scanDateDMY(tokens []byte, start int) (end int, ok bool) {
	var buf [10]byte
	n := 0
	j := start
	for j < len(tokens) && n < 10 {
		if bytes.HasPrefix(tokens[j:], caretBytes) {
			j += len(caretBytes)
			continue
		}
		b := tokens[j]
		if n == 2 || n == 5 {
			if b != '-' {
				return 0, false
			}
		} else {
			if !lex.IsDigit(b) {
				return 0, false
			}
		}
		buf[n] = b
		n++
		j++
	}
	if n != 10 {
		return 0, false
	}

	day := int(buf[0]-'0')*10 + int(buf[1]-'0')
	month := int(buf[3]-'0')*10 + int(buf[4]-'0')
	year := int(buf[6]-'0')*1000 + int(buf[7]-'0')*100 + int(buf[8]-'0')*10 + int(buf[9]-'0')
	if !isValidDate(day, month, year) {
		return 0, false
	}
	return j, true
}

func isValidDate(day, month, year int) bool {
	if year < 1000 || year > 2999 || month < 1 || month > 12 || day < 1 {
		return false
	}
	return day <= daysInMonth(month, year)
}

func daysInMonth(month, year int) int {
	switch month {
	case 2:
		if (year%4 == 0 && year%100 != 0) || year%400 == 0 {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}
