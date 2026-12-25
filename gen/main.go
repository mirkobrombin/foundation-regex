// Prints expressions, texts and what Go's regexp finds. Each line holds the
// expression and the text in hexadecimal and the places of every match, or
// "bad" when Go refuses the expression.
package main

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
)

var picked = []string{
	`a+b`, `(a|ab)(c|bcd)(d*)`, `(a*)*`, `(a*)+`, `(a|b)*?c`, `^a|b$`, `(?m)^\w+$`, `(?s)a.b`, `a.b`,
	`\bfoo\b`, `\Bo`, `[[:alpha:]]+`, `[^[:space:]]+`, `(?i)straße`, `(?i)k`, `(?i)[a-z]+`, `(?i)[^s]`,
	`\pL+`, `\p{Greek}+`, `\P{L}+`, `\p{Lu}`, `[\p{Lu}\d]+`, `[^\p{L}]`, `\p{^Greek}`, `(?P<y>\d{4})-(?<m>\d\d)`,
	`x*`, `(|a)*`, `(|a)+`, `(a|)+b`, `(a{2}){2,3}`, `a{,2}`, `a{2,}`, `a{0}b`, `(a){0}b`, `a{01}`, `{`, `a{`, `a{1`,
	`\Qa.b\E+`, `\Q.*`, `\x41\x{1F600}`, `\101`, `\07`, `[\x00-\x{10FFFF}]`, `[a-]`, `[-a]`, `[]a]`, `[^]a]`,
	`(?i:a)b`, `(?U)a+`, `(?U)a+?`, `a(?i)b|c`, `(?-i)a`, `(?i-s)a.`, `()`, `(?:)`, ``, `$`, `^`, `\z`, `\A`,
	`(\d+)\.(\d+)?`, `((a)|(b))*`, `(?:(a)|b)*`, `(?:a?)*?b`, `(a??)(a*)`, `[\d\-x]+`, `[^\D]`, `[\w.]+@[\w.]+`,
	`\_`, `\-\/`, `[[:^digit:]]`, `(?i)ſ`, `(?i)[k-k]`, `(?i)å`, `é|e`, `日.語`, `\s+`, `\S+`, `\v\f\a`,
	`*`, `a**`, `a*+`, `(`, `)`, `a)`, `(?`, `(?P<a`, `[a`, `[b-a]`, `\8`, `\y`, `a\`, `\p{Nope}`,
	`\pX`, `(?z)`, `[[:nope:]]`, `x{1001}`, `x{2,1}`, `(?i`, `\x{110000}`, `\xg`, `+`, `|*`, `(*)`, `(?P<é>a)`, `[a-\d]`,
	`(?)a`, `(?-)a`, `(?i--s)a`, `\1`, `(a)\1`, `\C`, `[\Q]`, `a|b|cd|`, `(a+)(b+)?|c`, `^(?:a|ab)$`, `^^a$$`, `(?m)$`,
}

var texts = []string{
	"", "a", "ab", "aab", "abcd", "aaaa", "b", "foo bar food", "a\nb", "ab\n", "Straße STRASSE", "Kelvin K k ſ s S",
	"αβγ ABΓ x1", "2026-12-25 x 1999-01", "a.b+a.bb", "A😀", "日本語 é e\u0301", "3.14 2. .5", "x-9--x", "me@x.org you@y",
	"  \t\n x", "[]{}()", "Å å Å", "_-/", "aXbXc", "ba\nab\n\nc", "a{,2}a{", "\a\v\f\a",
}

func atom(r *rand.Rand, deep int) string {
	switch r.Intn(14) {
	case 0, 1, 2, 3:
		return string("abcé"[r.Intn(3)])
	case 4:
		return "é"
	case 5:
		return "."
	case 6:
		return []string{"[ab]", "[^a]", "[a-c]", "[^b\\n]", "\\w", "\\W", "\\d", "[é-ü]"}[r.Intn(8)]
	case 7:
		return []string{"^", "$", "\\b", "\\B", "\\A", "\\z"}[r.Intn(6)]
	case 8:
		return "(?i:" + expression(r, deep-1) + ")"
	case 9, 10, 11:
		return "(" + expression(r, deep-1) + ")"
	case 12:
		return "(?:" + expression(r, deep-1) + ")"
	}
	return "(?m:" + expression(r, deep-1) + ")"
}

func expression(r *rand.Rand, deep int) string {
	if deep <= 0 {
		return string("abc"[r.Intn(3)])
	}
	var out strings.Builder
	for count := r.Intn(4); count >= 0; count-- {
		out.WriteString(atom(r, deep))
		if r.Intn(3) == 0 {
			out.WriteString([]string{"*", "+", "?", "*?", "+?", "??", "{2}", "{1,3}", "{0,2}?", "{2,}"}[r.Intn(10)])
		}
		if r.Intn(6) == 0 {
			out.WriteString("|")
		}
	}
	return out.String()
}

func text(r *rand.Rand) string {
	var out strings.Builder
	for count := r.Intn(12); count > 0; count-- {
		out.WriteString([]string{"a", "b", "c", "A", "B", "é", "É", "\n", " ", "1"}[r.Intn(10)])
	}
	return out.String()
}

func show(source, value string) {
	found, err := regexp.Compile(source)
	if err != nil {
		fmt.Printf("%x_ _ bad\n", source)
		return
	}
	places := fmt.Sprint(found.FindAllStringSubmatchIndex(value, -1))
	fmt.Printf("%x_ %x_ %s\n", source, value, strings.ReplaceAll(places, " ", ","))
}

func main() {
	for _, source := range picked {
		if _, err := regexp.Compile(source); err != nil {
			show(source, "")
			continue
		}
		for _, value := range texts {
			show(source, value)
		}
	}
	r := rand.New(rand.NewSource(7))
	for count := 0; count < 4000; count++ {
		source := expression(r, 3)
		show(source, text(r))
		show(source, text(r))
	}
}
