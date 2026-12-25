package lute

import (
	"strings"
	"testing"

	"github.com/88250/lute/editor"
)

func TestDateDisabledByDefault(t *testing.T) {
	l := New()
	l.SetVditorIR(true)
	got := l.Md2VditorIRDOM("08-12-2026 #journal")
	if strings.Contains(got, "vditor-ir__date") {
		t.Fatalf("expected date disabled by default, got: %s", got)
	}
}

func TestDateIRWYSIWYGHTMLAndRoundTrip(t *testing.T) {
	l := New()
	l.SetHashtag(true)
	l.SetDate(true)
	l.SetInlineMathAllowDigitAfterOpenMarker(true)
	l.SetVditorIR(true)

	md := strings.Join([]string{
		"# Plan 08-12-2026 #llm_prompt",
		"",
		"08-12-2026 #journal",
		"",
		"Dates: (15-12-2026), 29-02-2024., **25-12-2026**, and 01-01-2027:",
		"",
		"Skip: 2026-12-08, 31-02-2026, 29-02-2025, 31-04-2026, 00-12-2026, 12-13-2026, 108-12-2026, 08-12-20261, 08-12-2026-01, foo-08-12-2026, 08-12-2026.5, `08-12-2026`",
		"",
		"```",
		"08-12-2026",
		"```",
		"",
		"[link 08-12-2026](https://example.com/08-12-2026)",
		"",
		"$08-12-2026$",
		"",
	}, "\n")

	ir := l.Md2VditorIRDOM(md)
	for _, want := range []string{
		`<span class="vditor-ir__date" data-type="date">08-12-2026</span> <span class="vditor-ir__hashtag" data-type="hashtag">#journal</span>`,
		`(<span class="vditor-ir__date" data-type="date">15-12-2026</span>)`,
		`<span class="vditor-ir__date" data-type="date">29-02-2024</span>.`,
		`<strong data-newline="1"><span class="vditor-ir__date" data-type="date">25-12-2026</span></strong>`,
		`<span class="vditor-ir__date" data-type="date">01-01-2027</span>:`,
	} {
		if !strings.Contains(ir, want) {
			t.Errorf("IR missing %s\nfull IR: %s", want, ir)
		}
	}
	for _, forbid := range []string{
		`2026-12-08`,
		`31-02-2026`,
		`29-02-2025`,
		`31-04-2026`,
		`00-12-2026`,
		`12-13-2026`,
		`108-12-2026`,
		`08-12-20261`,
	} {
		if strings.Contains(ir, `data-type="date">`+forbid+`</span>`) {
			t.Errorf("IR unexpectedly highlighted %s\nfull IR: %s", forbid, ir)
		}
	}
	if gotCount := strings.Count(ir, `data-type="date">08-12-2026</span>`); gotCount != 2 {
		t.Errorf("expected exactly 2 highlighted 08-12-2026 spans (heading + journal line), got %d\nfull IR: %s", gotCount, ir)
	}

	// Heading ID parity with SetDate(false).
	base := New()
	base.SetHashtag(true)
	base.SetVditorIR(true)
	baseIR := base.Md2VditorIRDOM("# Plan 08-12-2026 #llm_prompt\n")
	if !strings.Contains(ir, `id="ir-Plan-08-12-2026--llm-prompt"`) || !strings.Contains(baseIR, `id="ir-Plan-08-12-2026--llm-prompt"`) {
		t.Errorf("heading ID mismatch:\nbase: %s\ndate: %s", baseIR, ir)
	}

	// Round-trip IR -> Markdown.
	rt := l.VditorIRDOM2Md(ir)
	for _, want := range []string{"08-12-2026 #journal", "(15-12-2026)", "29-02-2024.", "**25-12-2026**", "`08-12-2026`", "[link 08-12-2026](https://example.com/08-12-2026)"} {
		if !strings.Contains(rt, want) {
			t.Errorf("IR->Md missing %s\nfull Md: %s", want, rt)
		}
	}

	// Caret handling in SpinVditorIRDOM.
	for _, tc := range []struct {
		name string
		in   string
		want string
	}{
		{"mid", `<p data-block="0">08-<wbr>12-2026</p>`, `<span class="vditor-ir__date" data-type="date">08-<wbr>12-2026</span>`},
		{"end", `<p data-block="0">08-12-2026<wbr></p>`, `<span class="vditor-ir__date" data-type="date">08-12-2026</span><wbr>`},
		{"append_digit", `<p data-block="0">08-12-2026<wbr>1</p>`, `08-12-2026<wbr>1`},
		{"heading_expand", `<h2 data-block="0"><span class="vditor-ir__marker vditor-ir__marker--heading" data-type="heading-marker">## </span><span class="vditor-ir__date" data-type="date">08-<wbr>12-2026</span></h2>`, `vditor-ir__node--expand`},
	} {
		got := l.SpinVditorIRDOM(tc.in)
		if !strings.Contains(got, tc.want) {
			t.Errorf("SpinVditorIRDOM(%s): want %s\ngot: %s", tc.name, tc.want, got)
		}
	}

	// WYSIWYG mode.
	l.SetVditorIR(false)
	l.SetVditorWYSIWYG(true)
	w := l.Md2VditorDOM("08-12-2026 #journal")
	if !strings.Contains(w, `<span class="vditor-wysiwyg__date" data-type="date">08-12-2026</span>`) {
		t.Fatalf("WYSIWYG missing date span: %s", w)
	}
	if wMd := l.VditorDOM2Md(w); wMd != "08-12-2026 #journal\n" {
		t.Fatalf("WYSIWYG round-trip mismatch: %q", wMd)
	}
	wSpin := l.SpinVditorDOM(`<span class="vditor-wysiwyg__date" data-type="date">08-` + editor.FrontEndCaret + `12-2026</span>`)
	if !strings.Contains(wSpin, `<span class="vditor-wysiwyg__date" data-type="date">08-`+editor.FrontEndCaret+`12-2026</span>`) {
		t.Fatalf("SpinVditorDOM caret broken: %s", wSpin)
	}

	// HTML preview.
	l.SetVditorWYSIWYG(false)
	if h := l.Md2HTML("08-12-2026"); !strings.Contains(h, `<span class="date">08-12-2026</span>`) {
		t.Fatalf("HTML missing date span: %s", h)
	}
}
