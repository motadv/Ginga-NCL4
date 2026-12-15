package grammar

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"ncl4/engine/ncl/diagnostic"
)

type ValueType struct {
	Name    string
	About   string
	Reports diagnostic.Code
	problem func(value string) string
}

var (
	Text = ValueType{"text", "Any text.", diagnostic.ValueBreaksRule, func(string) string { return "" }}

	ID = ValueType{"id", "An NCName: a letter or `_`, then letters, digits, `.`, `-` or `_`.", diagnostic.InvalidID,
		func(v string) string {
			if !isNCName(v) {
				return fmt.Sprintf("%q is not an NCName", v)
			}
			return ""
		}}

	Reference = ValueType{"reference", "The id of another element, written `alias#id` when it comes from an imported document.", diagnostic.ValueBreaksRule,
		func(v string) string {
			id := v
			if alias, aliased, imported := strings.Cut(v, "#"); imported {
				if !isNCName(alias) {
					return fmt.Sprintf("%q is not an id or alias#id", v)
				}
				id = aliased
			}
			if !isNCName(id) {
				return fmt.Sprintf("%q is not an id or alias#id", v)
			}
			return ""
		}}

	Time = ValueType{"time", "Seconds, such as `5s` or `2.5s` (A.3.2.2 p.107).", diagnostic.TimeUnreadable,
		func(v string) string {
			if !seconds.MatchString(v) {
				return fmt.Sprintf("%q is not a time in seconds such as 5s; it acts as absent", v)
			}
			return ""
		}}

	MediaTime = ValueType{"media time", "Seconds such as `5s`, a time of day such as `20:30:00.5` (ISO 8601-1), or a date and time such as `2026-11-25T20:30:00-03:00` (RFC 9557) (A.3.6 p.118).", diagnostic.TimeUnreadable,
		func(v string) string {
			if !seconds.MatchString(v) && !timeOfDay.MatchString(v) && !dateTime.MatchString(v) {
				return fmt.Sprintf("%q is not seconds such as 5s, a time of day or a date and time; it acts as absent", v)
			}
			return ""
		}}

	Color = ValueType{"color", "A color name in any case, such as `white` or `WHITE`, or `#rrggbb` (A.3.2.2 p.107, CSS2).", diagnostic.ValueBreaksRule,
		func(v string) string {
			if !slices.Contains(colorNames, strings.ToLower(v)) && !hexColor.MatchString(v) {
				return fmt.Sprintf("%q is not a color name or #rrggbb", v)
			}
			return ""
		}}

	MIME = ValueType{"MIME type", "A MIME type `type/subtype` (IETF RFC 2046), such as `image/png` (A.3.5 p.111).", diagnostic.ValueBreaksRule,
		func(v string) string {
			top, sub, ok := strings.Cut(v, "/")
			if !ok || !slices.Contains(mimeTopLevel, strings.ToLower(top)) || !mimeToken.MatchString(sub) {
				return fmt.Sprintf("%q is not a MIME type", v)
			}
			return ""
		}}

	Min = ValueType{"min", "A whole number of 1 or more (A.3.9 p.131).", diagnostic.ValueBreaksRule,
		func(v string) string {
			if n, err := strconv.Atoi(v); err != nil || n < 1 {
				return fmt.Sprintf("%q is not a whole number of 1 or more", v)
			}
			return ""
		}}

	Max = ValueType{"max", "A whole number of 1 or more, or `unbounded` (A.3.9 p.131).", diagnostic.ValueBreaksRule,
		func(v string) string {
			if n, err := strconv.Atoi(v); v != "unbounded" && (err != nil || n < 1) {
				return fmt.Sprintf("%q is not a whole number of 1 or more, nor unbounded", v)
			}
			return ""
		}}

	Comparator  = oneOf("comparator", "A.3.9 p.134", "eq", "neq", "lt", "lte", "gt", "gte")
	Boolean     = oneOf("boolean operator", "A.3.9 p.131", "and", "or")
	Sequential  = oneOf("sequential operator", "A.3.9 p.133", "seq")
	TrueOrFalse = oneOf("true or false", "A.3.9 p.134", "true", "false")
	Instance    = oneOf("instance", "A.3.12 p.139", "new", "instSame", "gradSame")
	Transition  = oneOf("transition", "A.3.9 p.129", "starts", "stops", "aborts", "pauses", "resumes")
	ActionType  = oneOf("action type", "A.3.9 p.132", "start", "stop", "abort", "pause", "resume")
)

var ValueTypes = []ValueType{Text, ID, Reference, Time, MediaTime, Color, MIME, Min, Max, Comparator, Boolean, Sequential, TrueOrFalse, Instance, Transition, ActionType}

func oneOf(name, source string, values ...string) ValueType {
	quoted := "`" + strings.Join(values, "`, `") + "`"
	return ValueType{name, "One of " + quoted + " (" + source + ").", diagnostic.ValueBreaksRule,
		func(v string) string {
			if !slices.Contains(values, v) {
				return fmt.Sprintf("%q is not one of %s", v, strings.Join(values, ", "))
			}
			return ""
		}}
}

var (
	seconds      = regexp.MustCompile(`^\d+(\.\d+)?s$`)
	timeOfDay    = regexp.MustCompile(`^\d{2}:\d{2}(:\d{2}([.,]\d+)?)?$`)
	dateTime     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[Tt ]\d{2}:\d{2}:\d{2}([.,]\d+)?([Zz]|[+-]\d{2}:\d{2})(\[[^\]]+\])*$`)
	hexColor     = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	mimeToken    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9!#$&^_.+-]*$`)
	colorNames   = []string{"aqua", "black", "blue", "fuchsia", "gray", "green", "lime", "maroon", "navy", "olive", "purple", "red", "silver", "teal", "white", "yellow"}
	mimeTopLevel = []string{"text", "image", "audio", "video", "application", "multipart", "message", "model", "font"}
)

func isNCName(s string) bool {
	for i, r := range s {
		start := unicode.IsLetter(r) || r == '_'
		if !start && (i == 0 || !unicode.IsDigit(r) && r != '.' && r != '-' && !unicode.Is(unicode.Mn, r)) {
			return false
		}
	}
	return s != ""
}
