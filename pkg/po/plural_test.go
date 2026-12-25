package po

import "testing"

func TestPluralSingleValueForms(t *testing.T) {
	cases := []struct {
		forms  string
		single []bool
	}{
		{"nplurals=1; plural=0;", []bool{false}},
		{"nplurals=2; plural=(n != 1);", []bool{true, false}},
		{"nplurals=2; plural=(n > 1);", []bool{false, false}}, // French: form 0 is 0 and 1
		{"nplurals=3; plural=(n==1) ? 0 : (n>=2 && n<=4) ? 1 : 2;", []bool{true, false, false}},
		{"nplurals=6; plural=(n==0 ? 0 : n==1 ? 1 : n==2 ? 2 : n%100>=3 && n%100<=10 ? 3 : n%100>=11 ? 4 : 5);",
			[]bool{true, true, true, false, false, false}},
	}
	for _, c := range cases {
		p := PluralFor(c.forms, 0)
		if p.N != len(c.single) {
			t.Fatalf("%s: nplurals %d", c.forms, p.N)
		}
		for i, want := range c.single {
			if p.SingleValue(i) != want {
				t.Errorf("%s: form %d single = %v, want %v", c.forms, i, p.SingleValue(i), want)
			}
		}
	}
	// no formula: gettext's default for two forms
	if p := PluralFor("", 2); !p.SingleValue(0) || p.SingleValue(1) {
		t.Errorf("default two forms: %+v", p)
	}
}

// The checks msgfmt -c makes on plural placeholders (the errors reported by l10n.gnome.org).
func TestValidatePluralPlaceholdersLikeMsgfmt(t *testing.T) {
	entry := func(tr ...string) *Entry {
		return &Entry{ID: "One file", IDPlural: "%d files", Translation: tr, Flags: []string{"c-format"}}
	}
	id := PluralFor("nplurals=1; plural=0;", 1)
	if got := ValidateWith(entry("Satu berkas"), id); !has(got, IssuePluralPlaceholders) {
		t.Errorf("Indonesian msgstr[0] without %%d must fail like msgfmt, got %v", got)
	}
	if got := ValidateWith(entry("%d berkas"), id); len(got) != 0 {
		t.Errorf("Indonesian msgstr[0] with %%d is fine, got %v", got)
	}
	en := PluralFor("nplurals=2; plural=(n != 1);", 2)
	if got := ValidateWith(entry("One file", "%d files"), en); len(got) != 0 {
		t.Errorf("English singular form may drop %%d, got %v", got)
	}
	if got := ValidateWith(entry("One file", "Many files"), en); !has(got, IssuePluralPlaceholders) {
		t.Errorf("English plural form must keep %%d, got %v", got)
	}
	fr := PluralFor("nplurals=2; plural=(n > 1);", 2)
	if got := ValidateWith(entry("Un fichier", "%d fichiers"), fr); !has(got, IssuePluralPlaceholders) {
		t.Errorf("French form 0 covers 0 and 1, so it must keep %%d, got %v", got)
	}
	// two placeholders in the plural source
	two := &Entry{ID: "%s has one file", IDPlural: "%s has %d files", Translation: []string{"%s punya satu berkas"}, Flags: []string{"c-format"}}
	if got := ValidateWith(two, id); !has(got, IssuePluralPlaceholders) {
		t.Errorf("missing %%d next to %%s must fail, got %v", got)
	}
}

// Rust placeholders ({}, {name}); every expectation was checked against msgfmt -c.
func TestValidateRustFormatLikeMsgfmt(t *testing.T) {
	id := PluralFor("nplurals=1; plural=0;", 1)
	en := PluralFor("nplurals=2; plural=(n != 1);", 2)
	plural := func(tr ...string) *Entry {
		return &Entry{ID: "Added one song", IDPlural: "Added {} songs", Translation: tr, Flags: []string{"rust-format"}}
	}
	// the error l10n.gnome.org reported for Amberol
	if got := ValidateWith(plural("Menambahkan satu lagu"), id); !has(got, IssuePluralPlaceholders) {
		t.Errorf("msgstr[0] without {} must fail, got %v", got)
	}
	if got := ValidateWith(plural("Menambahkan {} lagu"), id); len(got) != 0 {
		t.Errorf("msgstr[0] with {} is fine, got %v", got)
	}
	if got := ValidateWith(plural("Added one song", "Added {} songs"), en); len(got) != 0 {
		t.Errorf("the singular form may drop {}, got %v", got)
	}

	cases := []struct {
		src, tr string
		ok      bool
	}{
		{"a {}", "b", false},
		{"a {name}", "b {nama}", false},
		{"a", "b {x}", false},
		{"a {name}", "b {name} {name}", true},
		{"a {} {}", "b {1} {0}", true},
		{"a {}", "b {0}", true},
		{"a {x:>5}", "b {x}", true},
		{"a {{x}} {y}", "b {{z}} {y}", true},
		{"a {{{x}}}", "b {x}", true},
		{"50% done {}", "{} selesai 50 %", true},
	}
	for _, c := range cases {
		e := &Entry{ID: c.src, Translation: []string{c.tr}, Flags: []string{"rust-format"}}
		if got := has(ValidateWith(e, id), IssuePlaceholders); got == c.ok {
			t.Errorf("%q -> %q: placeholder issue = %v", c.src, c.tr, got)
		}
	}
}

func has(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
