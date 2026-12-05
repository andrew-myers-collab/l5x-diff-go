// Package l5x reads two L5X controller exports and lists each real change.
package l5x

import "strings"

// Norm strips the text and collapses each run of whitespace to one space.
func Norm(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// Alarm holds the parts of an alarm tag that the compare reads.
type Alarm struct {
	Kind     string
	Messages map[string]string // message type -> text
	Enabled  map[string]bool   // limit name -> true when enabled
}

// Tag is one controller-scope or program-scope tag.
type Tag struct {
	Name, Scope, TagType, DataType, AliasFor, ExternalAccess, Description string
	Alarm                                                                 *Alarm
}

// Item is one rung or one ST line. ST lines have no comment.
type Item struct {
	Number  int
	Comment string
	Text    string
}

// Routine is one routine. FBD and SFC routines keep only a content hash.
type Routine struct {
	Name, Type, Description string
	Rungs, Lines            []Item
	RawHash                 string
}

// Program is one program with its tags and routines, keyed by lower-case name.
type Program struct {
	Name, Description string
	Tags              map[string]*Tag
	Routines          map[string]*Routine
}

// Project is one controller export.
type Project struct {
	Controller string
	Attrs      map[string]string
	DataTypes  map[string]string // lower-case name -> name
	AOIs       map[string]string // lower-case name -> name
	Tags       map[string]*Tag   // controller scope
	Programs   map[string]*Program
}

// Change is one change record. Program, Routine, OldNo, and NewNo are only sort and group keys.
type Change struct {
	Code, Kind, Path, Field, Old, New, Detail string

	Program, Routine string
	OldNo, NewNo     int
}
