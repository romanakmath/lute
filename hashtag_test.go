package lute

import (
	"strings"
	"testing"

	"github.com/88250/lute/editor"
)

func TestHashtagDisabledByDefault(t *testing.T) {
	l := New()
	l.SetVditorIR(true)
	got := l.Md2VditorIRDOM("Hello #samplehashtag world")
	if strings.Contains(got, "vditor-ir__hashtag") {
		t.Fatalf("expected hashtag disabled by default, got: %s", got)
	}
}

func TestHashtagIRWYSIWYGHTMLAndRoundTrip(t *testing.T) {
	l := New()
	l.SetHashtag(true)

	l.SetVditorIR(true)
	md := "# Title #llm_prompt #gemini4hydrogen\n\nParagraph with #samplehashtag, #русский, #über_1, (#nested/tag-2), **#boldtag**, and plain `code #not_a_tag`, #a, #2563eb, #abcdef, word#not, https://example.com/#frag, ##no.\n\n```\n#in_code\n```\n\n[link #in_link](https://example.com/#in_url)\n\n$#in_math$\n"
	ir := l.Md2VditorIRDOM(md)
	for _, want := range []string{
		`<span class="vditor-ir__hashtag" data-type="hashtag">#llm_prompt</span>`,
		`<span class="vditor-ir__hashtag" data-type="hashtag">#gemini4hydrogen</span>`,
		`<span class="vditor-ir__hashtag" data-type="hashtag">#samplehashtag</span>`,
		`<span class="vditor-ir__hashtag" data-type="hashtag">#русский</span>`,
		`<span class="vditor-ir__hashtag" data-type="hashtag">#über_1</span>`,
		`<span class="vditor-ir__hashtag" data-type="hashtag">#nested/tag-2</span>`,
		`<span class="vditor-ir__hashtag" data-type="hashtag">#boldtag</span>`,
	} {
		if !strings.Contains(ir, want) {
			t.Errorf("IR missing %s\nfull IR: %s", want, ir)
		}
	}
	for _, forbid := range []string{
		`#not_a_tag`,
		`#a`,
		`#2563eb`,
		`#abcdef`,
		`#not`,
		`#frag`,
		`#no`,
		`#in_code`,
		`#in_link`,
		`#in_url`,
		`#in_math`,
	} {
		if strings.Contains(ir, `data-type="hashtag">`+forbid+`</span>`) {
			t.Errorf("IR unexpectedly highlighted %s\nfull IR: %s", forbid, ir)
		}
	}

	rt := l.VditorIRDOM2Md(ir)
	for _, want := range []string{"#llm_prompt", "#samplehashtag", "#русский", "#über_1", "#nested/tag-2", "**#boldtag**", "`code #not_a_tag`", "#2563eb", "#abcdef", "https://example.com/#frag"} {
		if !strings.Contains(rt, want) {
			t.Errorf("IR->Md missing %s\nfull Md: %s", want, rt)
		}
	}

	// Caret preservation during SpinVditorIRDOM
	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{"mid", `<p data-block="0">hi <span class="vditor-ir__hashtag" data-type="hashtag">#sample<wbr>hashtag</span> ok</p>`, `<span class="vditor-ir__hashtag" data-type="hashtag">#sample<wbr>hashtag</span>`},
		{"after_hash", `<p data-block="0">hi <span class="vditor-ir__hashtag" data-type="hashtag">#<wbr>sample</span> ok</p>`, `<span class="vditor-ir__hashtag" data-type="hashtag">#<wbr>sample</span>`},
		{"end", `<p data-block="0">hi <span class="vditor-ir__hashtag" data-type="hashtag">#sample<wbr></span> ok</p>`, `<span class="vditor-ir__hashtag" data-type="hashtag">#sample<wbr></span>`},
		{"space_exit", `<p data-block="0">hi <span class="vditor-ir__hashtag" data-type="hashtag">#sample <wbr></span>ok</p>`, `<span class="vditor-ir__hashtag" data-type="hashtag">#sample</span> <wbr>ok`},
		{"before_hash", `<p data-block="0">hi <wbr><span class="vditor-ir__hashtag" data-type="hashtag">#sample</span> ok</p>`, `<wbr><span class="vditor-ir__hashtag" data-type="hashtag">#sample</span>`},
		{"shrink_to_1", `<p data-block="0">hi <span class="vditor-ir__hashtag" data-type="hashtag">#a<wbr></span> ok</p>`, `hi #a<wbr> ok`},
		{"only_hash", `<p data-block="0">hi #<wbr> ok</p>`, `hi #<wbr> ok`},
	} {
		got := l.SpinVditorIRDOM(tc.in)
		if !strings.Contains(got, tc.want) {
			t.Errorf("SpinVditorIRDOM(%s): want %s\ngot: %s", tc.name, tc.want, got)
		}
	}

	// WYSIWYG mode
	l.SetVditorIR(false)
	l.SetVditorWYSIWYG(true)
	w := l.Md2VditorDOM("Hello #samplehashtag world")
	if !strings.Contains(w, `<span class="vditor-wysiwyg__hashtag" data-type="hashtag">#samplehashtag</span>`) {
		t.Fatalf("WYSIWYG missing hashtag span: %s", w)
	}
	wMd := l.VditorDOM2Md(w)
	if wMd != "Hello #samplehashtag world\n" {
		t.Fatalf("WYSIWYG round-trip mismatch: %q", wMd)
	}
	wSpin := l.SpinVditorDOM(`Hello <span class="vditor-wysiwyg__hashtag" data-type="hashtag">#sam` + editor.FrontEndCaret + `ple</span>`)
	if !strings.Contains(wSpin, `<span class="vditor-wysiwyg__hashtag" data-type="hashtag">#sam`+editor.FrontEndCaret+`ple</span>`) {
		t.Fatalf("SpinVditorDOM caret broken: %s", wSpin)
	}

	// HTML preview
	l.SetVditorWYSIWYG(false)
	htmlOut := l.Md2HTML("Hello #samplehashtag world")
	if !strings.Contains(htmlOut, `<span class="hashtag">#samplehashtag</span>`) {
		t.Fatalf("HTML missing hashtag span: %s", htmlOut)
	}
}

func TestHashtagPreservesHeadingTextAndLongTagRejection(t *testing.T) {
	longTag := "#" + strings.Repeat("a", 50)
	base := New()
	base.SetVditorIR(true)
	baseIR := base.Md2VditorIRDOM("# Heading #llm_prompt\n\n" + longTag + " #ok\n")
	if !strings.Contains(baseIR, `id="ir-Heading--llm-prompt"`) {
		t.Fatalf("unexpected baseline heading id: %s", baseIR)
	}

	l := New()
	l.SetHashtag(true)
	l.SetVditorIR(true)

	ir := l.Md2VditorIRDOM("# Heading #llm_prompt\n\n" + longTag + " #ok\n")
	if !strings.Contains(ir, `id="ir-Heading--llm-prompt"`) {
		t.Fatalf("heading id changed unexpectedly: %s", ir)
	}
	if strings.Contains(ir, longTag+`</span>`) {
		t.Fatalf("overlong tag should not match: %s", ir)
	}
	if !strings.Contains(ir, `<span class="vditor-ir__hashtag" data-type="hashtag">#ok</span>`) {
		t.Fatalf("valid tag missing: %s", ir)
	}
	// Caret inside a hashtag inside a heading must still expand the heading node.
	caretIR := l.SpinVditorIRDOM(`<h1 data-block="0"><span class="vditor-ir__marker vditor-ir__marker--heading" data-type="heading-marker"># </span>Heading <span class="vditor-ir__hashtag" data-type="hashtag">#llm<wbr>_prompt</span></h1>`)
	if !strings.Contains(caretIR, `vditor-ir__node--expand`) {
		t.Fatalf("heading did not expand with caret inside hashtag: %s", caretIR)
	}
	// Escaped \#tag must not be highlighted as a hashtag.
	escapedIR := l.Md2VditorIRDOM(`\#escaped`)
	if strings.Contains(escapedIR, `vditor-ir__hashtag`) {
		t.Fatalf("escaped hashtag unexpectedly highlighted: %s", escapedIR)
	}
}
