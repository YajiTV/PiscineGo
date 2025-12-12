package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// os.Args[0] contient le chemin complet du programme
	progPath := os.Args[0]
	// On cherche le dernier '/' pour isoler le nom du programme
	lastSlash := -1
	for i, r := range progPath {
		if r == '/' {
			lastSlash = i
		}
	}
	// Le nom du programme est la sous-chaîne après le dernier '/'
	name := progPath[lastSlash+1:]
	// On l’affiche rune par rune
	for _, r := range name {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
