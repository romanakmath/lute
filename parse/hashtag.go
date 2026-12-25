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
	"github.com/88250/lute/editor"
	"github.com/88250/lute/lex"
)

var caretBytes = []byte(editor.Caret)

// hashtag splits open #hashtag tokens out of plain text nodes.
// Structural nodes (code, math, links, images, HTML, closed #Tag#) are skipped.
func (t *Tree) hashtag(node *ast.Node) {
	for child := node.FirstChild; nil != child; {
		next := child.Next
		switch child.Type {
		case ast.NodeText:
			t.hashtag0(child)
		case ast.NodeEmphasis, ast.NodeStrong, ast.NodeStrikethrough, ast.NodeMark, ast.NodeSup, ast.NodeSub, ast.NodeUnderline:
			t.hashtag(child)
		}
		child = next
	}
}

func (t *Tree) hashtag0(node *ast.Node) {
	tokens := node.Tokens
	if !bytes.ContainsRune(tokens, '#') {
		return
	}

	first := node
	cur := node
	cur.Tokens = nil
	pos := 0
	length := len(tokens)

	for i := 0; i < length; {
		if lex.ItemCrosshatch != tokens[i] {
			i++
			continue
		}

		if !isHashtagStartAllowed(first, tokens, i) {
			i++
			continue
		}

		end, ok := scanHashtag(tokens, i)
		if !ok {
			i++
			continue
		}

		if i > pos {
			cur.Tokens = append(cur.Tokens, tokens[pos:i]...)
		}

		tagNode := &ast.Node{Type: ast.NodeHashtag, Tokens: tokens[i:end]}
		if len(cur.Tokens) > 0 {
			cur.InsertAfter(tagNode)
			nextText := &ast.Node{Type: ast.NodeText}
			tagNode.InsertAfter(nextText)
			cur = nextText
		} else {
			cur.InsertBefore(tagNode)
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

func isHashtagStartAllowed(node *ast.Node, tokens []byte, idx int) bool {
	if idx == 0 {
		return isHashtagNodeStartAllowed(node)
	}
	j := idx
	for j > 0 {
		if bytes.HasSuffix(tokens[:j], caretBytes) {
			j -= len(caretBytes)
			continue
		}
		r, _ := utf8.DecodeLastRune(tokens[:j])
		return isHashtagBoundaryRune(r)
	}
	return isHashtagNodeStartAllowed(node)
}

func isHashtagNodeStartAllowed(node *ast.Node) bool {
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
				return isHashtagBoundaryRune(r)
			}
			continue
		default:
			return false
		}
	}
	return true
}

func isHashtagBoundaryRune(r rune) bool {
	return unicode.IsSpace(r) || r == ',' || r == '('
}

func scanHashtag(tokens []byte, start int) (end int, ok bool) {
	j := start + 1
	length := len(tokens)
	var clean []rune
	trailingCaretEnd := -1

	for j < length {
		if bytes.HasPrefix(tokens[j:], caretBytes) {
			j += len(caretBytes)
			if len(clean) > 0 {
				trailingCaretEnd = j
			}
			continue
		}
		r, size := utf8.DecodeRune(tokens[j:])
		if len(clean) == 0 {
			if !unicode.IsLetter(r) {
				return 0, false
			}
			clean = append(clean, r)
			trailingCaretEnd = -1
			j += size
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '/' || r == '-' {
			clean = append(clean, r)
			if len(clean) > 49 {
				return 0, false
			}
			trailingCaretEnd = -1
			j += size
			continue
		}
		break
	}

	if len(clean) < 2 || len(clean) > 49 {
		return 0, false
	}
	if isHexColor6(clean) {
		return 0, false
	}
	if trailingCaretEnd != -1 {
		return trailingCaretEnd, true
	}
	return j, true
}

func isHexColor6(runes []rune) bool {
	if len(runes) != 6 {
		return false
	}
	for _, r := range runes {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}
