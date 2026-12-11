package partyrobot

import "strconv"
import "strings"
import "unicode/utf8"

// Welcome greets a person by name.
func Welcome(name string) string {
	return "Welcome to my party, " + name + "!"
}

// HappyBirthday wishes happy birthday to the birthday person and exclaims their age.
func HappyBirthday(name string, age int) string {
	return "Happy birthday " + name + "! You are now " + strconv.Itoa(age) + " years old!"
}

// AssignTable assigns a table to each guest.
func AssignTable(name string, table int, neighbor string, direction string, distance float64) string {
	var t = strconv.Itoa(table)
	var digits = utf8.RuneCountInString(t)
	var zeros = strings.Repeat("0", 3 - digits)
	var tables = zeros + t
	var r = "Welcome to my party, " + name + "!\nYou have been assigned to table " + tables + ". Your table is " + direction + ", exactly " + strconv.FormatFloat(distance, 'f', 1, 64) + " meters from here.\nYou will be sitting next to " + neighbor + "."

	
	return r
}
