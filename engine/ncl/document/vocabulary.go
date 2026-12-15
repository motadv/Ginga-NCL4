package document

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

type Anchor string

const LambdaAnchor Anchor = ""

// CurrentTimeAnchor is the currentTime property, which a seek sets (A.3.6 p.119).
const CurrentTimeAnchor Anchor = "currentTime"

type EventKey struct {
	Anchor    Anchor
	EventType string
	Key       string
}

type EventState int

const (
	StateSleeping EventState = iota
	StateOccurring
	StatePaused
)

func (s EventState) String() string {
	return [...]string{"Sleeping", "Occurring", "Paused"}[s]
}

func (s EventState) NCLName() string {
	return [...]string{"sleeping", "occurring", "paused"}[s]
}

type Action int

const (
	Start Action = iota
	Stop
	Abort
	Pause
	Resume
)

const RepeatIndefinite = -1

const (
	RoleOnBegin               = "onBegin"
	RoleOnEnd                 = "onEnd"
	RoleOnAbort               = "onAbort"
	RoleOnPause               = "onPause"
	RoleOnResume              = "onResume"
	RoleOnSelection           = "onSelection"
	RoleOnHandPoseRecognition = "onHandPoseRecognition"
	RoleOnBeginAttribution    = "onBeginAttribution"
	RoleOnEndAttribution      = "onEndAttribution"
	RoleOnBeginPreparation    = "onBeginPreparation"
	RoleOnEndPreparation      = "onEndPreparation"
	RoleOnAbortPreparation    = "onAbortPreparation"
	RoleOnPausePreparation    = "onPausePreparation"
	RoleOnResumePreparation   = "onResumePreparation"
)

const (
	RoleStart             = "start"
	RoleStop              = "stop"
	RoleAbort             = "abort"
	RolePause             = "pause"
	RoleResume            = "resume"
	RoleSet               = "set"
	RoleStartPreparation  = "startPreparation"
	RoleAbortPreparation  = "abortPreparation"
	RolePausePreparation  = "pausePreparation"
	RoleResumePreparation = "resumePreparation"
)

const (
	EventTypePresentation = "presentation"
	EventTypeSelection    = "selection"
	EventTypeAttribution  = "attribution"
	EventTypePreparation  = "preparation"

	EventTypeHandPoseRecognition = "handPoseRecognition"
)

const (
	AttributeTypeNodeProperty = "nodeProperty"
	AttributeTypeOccurrences  = "occurrences"
	AttributeTypeRepetitions  = "repetitions"
	AttributeTypeState        = "state"
)

const (
	TransitionStarts  = "starts"
	TransitionStops   = "stops"
	TransitionAborts  = "aborts"
	TransitionPauses  = "pauses"
	TransitionResumes = "resumes"
)

var conditionRoleDefaults = map[string][2]string{
	RoleOnBegin:               {EventTypePresentation, TransitionStarts},
	RoleOnEnd:                 {EventTypePresentation, TransitionStops},
	RoleOnAbort:               {EventTypePresentation, TransitionAborts},
	RoleOnPause:               {EventTypePresentation, TransitionPauses},
	RoleOnResume:              {EventTypePresentation, TransitionResumes},
	RoleOnSelection:           {EventTypeSelection, TransitionStarts},
	RoleOnHandPoseRecognition: {EventTypeHandPoseRecognition, TransitionStarts},
	RoleOnBeginAttribution:    {EventTypeAttribution, TransitionStarts},
	RoleOnEndAttribution:      {EventTypeAttribution, TransitionStops},

	RoleOnBeginPreparation:  {EventTypePreparation, TransitionStarts},
	RoleOnEndPreparation:    {EventTypePreparation, TransitionStops},
	RoleOnAbortPreparation:  {EventTypePreparation, TransitionAborts},
	RoleOnPausePreparation:  {EventTypePreparation, TransitionPauses},
	RoleOnResumePreparation: {EventTypePreparation, TransitionResumes},
}

type actionDefault struct {
	eventType string
	action    Action
}

// actionRoleDefaults is Table A.26 (A.3.9 p.132).
var actionRoleDefaults = map[string]actionDefault{
	RoleStart:             {EventTypePresentation, Start},
	RoleStop:              {EventTypePresentation, Stop},
	RoleAbort:             {EventTypePresentation, Abort},
	RolePause:             {EventTypePresentation, Pause},
	RoleResume:            {EventTypePresentation, Resume},
	RoleSet:               {EventTypeAttribution, Start},
	RoleStartPreparation:  {EventTypePreparation, Start},
	RoleAbortPreparation:  {EventTypePreparation, Abort},
	RolePausePreparation:  {EventTypePreparation, Pause},
	RoleResumePreparation: {EventTypePreparation, Resume},
}

var actionTypes = map[string]Action{"start": Start, "stop": Stop, "abort": Abort, "pause": Pause, "resume": Resume}

// ResolveActionEvent lets a written eventType or actionType replace its reserved role's default, as ResolveConditionEvent does (A.3.9 p.132).
func ResolveActionEvent(eventType, actionType, role string) (string, Action, bool) {
	d, reserved := actionRoleDefaults[role]
	if eventType == "" {
		eventType = d.eventType
	}
	action, read := d.action, reserved
	if actionType != "" {
		action, read = actionTypes[actionType]
	}
	if eventType == "" || !read {
		return "", 0, false
	}
	return eventType, action, true
}

func ResolveConditionEvent(eventType, transition, role string) (string, string, bool) {
	if d, ok := conditionRoleDefaults[role]; ok {
		et := eventType
		if et == "" {
			et = d[0]
		}
		tr := transition
		if tr == "" {
			tr = d[1]
		}
		return et, tr, true
	}

	if eventType != "" && transition != "" {
		return eventType, transition, true
	}
	return "", "", false
}

func AnyNameRole(value string) (string, bool) {
	name, ok := strings.CutPrefix(value, "$")
	if !ok || name == "" || strings.ContainsAny(name, "$ \t\r\n") {
		return "", false
	}
	_, condition := conditionRoleDefaults[name]
	if _, action := actionRoleDefaults[name]; condition || action {
		return "", false
	}
	return name, true
}

const (
	ComparatorEQ  = "eq"
	ComparatorNEQ = "neq"
	ComparatorLT  = "lt"
	ComparatorLTE = "lte"
	ComparatorGT  = "gt"
	ComparatorGTE = "gte"
)

var Comparators = map[string]bool{
	ComparatorEQ:  true,
	ComparatorNEQ: true,
	ComparatorLT:  true,
	ComparatorLTE: true,
	ComparatorGT:  true,
	ComparatorGTE: true,
}

const (
	OperatorAnd = "and"
	OperatorOr  = "or"
)

func Compare(v1, v2, comparator string) bool {
	n1, err1 := strconv.ParseFloat(v1, 64)
	n2, err2 := strconv.ParseFloat(v2, 64)
	if err1 == nil && err2 == nil {
		switch comparator {
		case ComparatorEQ:
			return n1 == n2
		case ComparatorNEQ:
			return n1 != n2
		case ComparatorLT:
			return n1 < n2
		case ComparatorLTE:
			return n1 <= n2
		case ComparatorGT:
			return n1 > n2
		case ComparatorGTE:
			return n1 >= n2
		}
	}
	switch comparator {
	case ComparatorEQ:
		return v1 == v2
	case ComparatorNEQ:
		return v1 != v2
	}
	return false
}

var secondsRegex = regexp.MustCompile(`^\d+(\.\d+)?s$`)

func ParseTime(s string) (float64, bool) {
	if !secondsRegex.MatchString(s) {
		return 0, false
	}
	v, err := strconv.ParseFloat(s[:len(s)-1], 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

const (
	SettingsMediaType      = "application/x-ginga-settings"
	SettingsMediaTypeAlias = "application/x-ncl-settings"
)

const (
	NCLuaMediaType      = "application/x-ginga-NCLua"
	NCLuaMediaTypeAlias = "application/x-ncl-NCLua"
)

func IsNCLuaMediaType(t string) bool {
	return t == NCLuaMediaType || t == NCLuaMediaTypeAlias
}

const (
	NCLMediaType      = "application/x-ginga-NCL"
	NCLMediaTypeAlias = "application/x-ncl-NCL"
)

// IsNCLMediaType says t is a whole NCL document, which the Nested documents module plays (A.3.5 p.112).
func IsNCLMediaType(t string) bool {
	return t == NCLMediaType || t == NCLMediaTypeAlias
}

func IsSettingsMediaType(t string) bool {
	return t == SettingsMediaType || t == SettingsMediaTypeAlias
}

const OctetStream = "application/octet-stream"

var mimeByExtension = map[string]string{
	".htm":    "text/html",
	".html":   "text/html",
	".txt":    "text/plain",
	".css":    "text/css",
	".xml":    "text/xml",
	".png":    "image/png",
	".gif":    "image/gif",
	".jpg":    "image/jpeg",
	".jpeg":   "image/jpeg",
	".svg":    "image/svg+xml",
	".webp":   "image/webp",
	".bmp":    "image/bmp",
	".ncl":    "application/x-ginga-NCL",
	".lua":    NCLuaMediaType,
	".ncl360": "application/x-ncl360",
	".m3u8":   "application/vnd.apple.mpegurl",
	".m3u":    "application/vnd.apple.mpegurl",
	".mpd":    "application/dash+xml",
	".mp4":    "video/mp4",
	".m4v":    "video/mp4",
	".webm":   "video/webm",
	".ogv":    "video/ogg",
	".mp3":    "audio/mpeg",
	".m4a":    "audio/mp4",
	".aac":    "audio/aac",
	".ogg":    "audio/ogg",
	".oga":    "audio/ogg",
	".opus":   "audio/ogg",
	".wav":    "audio/wav",
	".flac":   "audio/flac",
}

func MIME(declaredType, src string) string {
	if declaredType != "" {
		return declaredType
	}
	if t, ok := mimeByExtension[strings.ToLower(path.Ext(src))]; ok {
		return t
	}
	return OctetStream
}
