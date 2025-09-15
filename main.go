package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

// Ensures gofmt doesn't remove the "bytes" import above (feel free to remove this!)
var _ = bytes.ContainsAny

// Usage: echo <input_text> | your_program.sh -E <pattern>

type Algo struct {
	Regexp  string
	Text    []byte
	TextIdx int
	RegIdx  int
}

func (a *Algo) wordgroup() int {
	if len(a.Regexp) > 1 && a.Regexp[a.RegIdx] == '[' && a.TextIdx < len(a.Text) {
		regIdx := a.RegIdx
		textIdx := a.TextIdx
		chars := ""
		negative := false
		a.RegIdx++
		valid := false
		i := a.TextIdx
		c := 0

		//Der Matchcount muss der Länge von chars gleichen
		//Dann sind wir ready und valid
		matchCount := 0

		for {
			if a.RegIdx >= len(a.Regexp) {
				return 1
			}
			if a.Regexp[a.RegIdx] == '^' {
				negative = true
				a.RegIdx++
				continue
			}
			if a.Regexp[a.RegIdx] == ']' {
				a.RegIdx++
				break
			}
			chars += string(a.Regexp[a.RegIdx])
			a.RegIdx++
		}
		if len(chars) > len(a.Text) {
			if !negative {
				for _, tch := range a.Text {
					for _, ch := range chars {
						if tch == byte(ch) {
							return 0
						}
					}
				}
			}
			return 1
		}

		if !negative {
			for i < len(a.Text) {
				for c < len(chars) {
					if a.Text[i] == chars[c] {
						i++
						matchCount++
					} else {
						return 1
					}
					if matchCount == len(chars) {
						valid = true
						goto ESCAPE
					}
					c++
				}
				i++
			}
		} else {
			matchCount = 0
			for _, ch := range chars {
				for _, tch := range a.Text {
					if byte(ch) == tch {
						matchCount++
					}
				}
			}
			valid = true
			if matchCount >= len(chars) {
				valid = false
			}
		}

	ESCAPE:
		if valid {
			a.TextIdx = i
			//Anzahl der Charaktäre + Klammern
			return a.Matchhere()
		}
		//Reset zum Start bitte
		a.RegIdx = regIdx
		a.TextIdx = textIdx
		return 1
	}
	return 1
}

func (a *Algo) Matchhere() int {
	if a.RegIdx+1 < len(a.Regexp) && a.Regexp[a.RegIdx+1] == '?' {
		if a.Regexp[a.RegIdx+1] == '?' {
			a.TextIdx += 1
			a.RegIdx += 2
			if a.TextIdx < len(a.Text) && a.RegIdx < len(a.Regexp) && a.Text[a.TextIdx] != a.Regexp[a.RegIdx] {
				return 1
			}
		}
		return 0
	}

	if a.RegIdx >= len(a.Regexp) || a.Regexp[a.RegIdx] == '$' {
		return 0
	}

	if a.TextIdx < len(a.Text) && a.RegIdx < len(a.Regexp) && (a.Regexp[a.RegIdx] == '+') {
		a.TextIdx++
		a.RegIdx++
		if a.TextIdx >= len(a.Text) {
			return 0
		}
		return a.Matchhere()
	}

	if a.TextIdx < len(a.Text) && a.RegIdx < len(a.Regexp) && (a.Text[a.TextIdx] == a.Regexp[a.RegIdx]) {
		a.TextIdx++
		a.RegIdx++
		if a.TextIdx < len(a.Text) && a.RegIdx < len(a.Regexp) && a.Regexp[a.RegIdx] == '$' {
			if a.Text[a.TextIdx-1] != ' ' || a.TextIdx != len(a.Text)-1 {
				return 1
			}
			return 0
		}
		return a.Matchhere()
	}

	if a.TextIdx < len(a.Text) && a.RegIdx < len(a.Regexp) && (a.Regexp[a.RegIdx] == '^') {
		//Wir überspringen das Circumflex für Zeichenkette die kein neues Wort abbildet.
		if a.TextIdx > 0 && a.Text[a.TextIdx-1] != ' ' {
			return 1
		}
		a.RegIdx++
		return a.Matchhere()
	}

	//Zahlen bearbeiten.
	if len(a.Regexp) > 1 && len(a.Regexp) > a.RegIdx+1 && a.Regexp[a.RegIdx] == '\\' && a.Regexp[a.RegIdx+1] == 'd' && a.TextIdx < len(a.Text) {
		chars := "0123456789"
		valid := false
		for _, ch := range chars {
			if a.Text[a.TextIdx] == byte(ch) {
				valid = true
				break
			}
		}
		if valid {
			a.TextIdx++
			a.RegIdx += 2
			return a.Matchhere()
		}
		return 1
	}

	//Wörter und Zahlen bearbeiten
	if len(a.Regexp) > 1 && len(a.Regexp) > a.RegIdx+1 && a.Regexp[a.RegIdx] == '\\' && a.Regexp[a.RegIdx+1] == 'w' && a.TextIdx < len(a.Text) {
		chars := "_0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
		valid := false
		for _, ch := range chars {
			if a.Text[a.TextIdx] == byte(ch) {
				valid = true
				break
			}
		}
		if valid {
			a.TextIdx++
			a.RegIdx += 2
			return a.Matchhere()
		}
		return 1
	}

	// Wortgruppen bearbeiten
	if a.wordgroup() == 0 {
		return 0
	}
	return 1
}

func (a *Algo) Match() int {
	for start := 0; start <= len(a.Text); start++ {
		a.TextIdx = start
		a.RegIdx = 0
		if a.Matchhere() == 0 {
			return 0
		}
	}
	return 1
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "usage: mygrep -E <pattern>\n")
		os.Exit(2) // 1 means no lines were selected, >1 means error
	}
	switch os.Args[1] {
	case "-E":
		if len(os.Args[2]) == 0 {
			os.Exit(2)
		}
		input, _ := io.ReadAll(os.Stdin)
		a := Algo{Text: input, Regexp: os.Args[2], TextIdx: 0, RegIdx: 0}
		result := a.Match()
		os.Exit(result)
	default:
		fmt.Fprintf(os.Stderr, "usage: mygrep -E <pattern>\n mygrep -D <pattern>\n")
		os.Exit(2)
	}
}
