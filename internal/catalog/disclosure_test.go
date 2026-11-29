package catalog

import (
	"strings"
	"testing"
)

func TestAIDisclosureText(t *testing.T) {
	if para, tr := AIDisclosureText(0, 5, []string{"gpt-4o-mini"}); para != "" || tr != nil {
		t.Fatalf("no AI strings: %q %v", para, tr)
	}
	para, tr := AIDisclosureText(3, 5, []string{"claude-opus-5-5", "gpt-4o-mini"})
	if !strings.Contains(para, "LLM disclosure: 3 of 5 strings were first drafted by a large language model (claude-opus-5-5, gpt-4o-mini)") {
		t.Fatalf("paragraph: %q", para)
	}
	if len(tr) != 2 || tr[0] != "Assisted-by: claude-opus-5-5 (via Pelokalan)" || tr[1] != "Assisted-by: gpt-4o-mini (via Pelokalan)" {
		t.Fatalf("trailers: %v", tr)
	}
	if para, _ := AIDisclosureText(1, 1, nil); !strings.Contains(para, "1 of 1 string was first drafted by a large language model in") {
		t.Fatalf("one string: %q", para)
	}
}
