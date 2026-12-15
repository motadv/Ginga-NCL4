package links

import (
	"strconv"

	"ncl4/engine/kernel/boundary"
	"ncl4/engine/ncl/document"
)

func evaluate(link preparedLink, trigger boundary.Trigger, v Reader, latch latches) bool {
	connector := link.Connector
	if connector.SimpleCondition.Role != "" {
		return evalSimpleCondition(link, &connector.SimpleCondition, trigger, v.Addressing(), latch, "role:"+connector.SimpleCondition.Role)
	}
	return evalCompoundCondition(link, &connector.CompoundCondition, trigger, reader{v, v.Addressing()}, latch, "c")
}

var keyMatchers = map[string]func(condKey, eventKey string) bool{
	document.EventTypeHandPoseRecognition: matchHandPoseKey,
}

func keyMatches(eventType, condKey, eventKey string) bool {
	if condKey == "" {
		return true
	}
	if match, ok := keyMatchers[eventType]; ok {
		return match(condKey, eventKey)
	}
	return condKey == eventKey
}

func evalSimpleCondition(link preparedLink, sc *document.SimpleCondition, trigger boundary.Trigger, addressing document.Addressing, latch latches, group string) bool {
	et, tr, ok := document.ResolveConditionEvent(sc.EventType, sc.Transition, sc.Role)
	if !ok {
		return false
	}
	if trigger.Event.EventType != et || trigger.Event.Transition != tr {
		return false
	}

	matchedID := ""
	seen := map[string]bool{}
	total := 0
	for i, b := range link.Binds {
		if b.Role != sc.Role {
			continue
		}
		a, addressed := link.addressedAnchor(i, addressing)
		id := "\x01" + b.Component + "\x00" + b.Interface
		if addressed {
			id = a.Node().Path + "\x00" + string(a.Anchor())
		}
		if !seen[id] {
			seen[id] = true
			total++
		}
		if addressed && trigger.Event.ComponentPath == a.Node().Path && trigger.Event.Anchor == a.Anchor() {
			condKey := link.bindParams(i).substitute(sc.Key)
			if keyMatches(et, condKey, trigger.Key) && (condKey != "" || !trigger.NamedKeyOnly) {
				matchedID = id
			}
		}
	}
	if total == 0 || matchedID == "" {
		return false
	}

	qualifier := sc.Qualifier
	if qualifier == "" {
		qualifier = document.OperatorOr
	}
	if qualifier == document.OperatorAnd {
		if total == 1 {
			return true
		}
		return latch.mark(link.ref, group, matchedID, total)
	}
	return true
}

func evalCompoundCondition(link preparedLink, cond *document.CompoundCondition, trigger boundary.Trigger, state reader, latch latches, group string) bool {
	switch cond.Operator {
	case document.OperatorAnd:
		for i := range cond.AssessmentStatements {
			if evalAssessmentStatement(&cond.AssessmentStatements[i], link, state) != truthTrue {
				return false
			}
		}
		for i := range cond.CompoundStatements {
			if evalCompoundStatement(&cond.CompoundStatements[i], link, state) != truthTrue {
				return false
			}
		}
		total := len(cond.SimpleConditions) + len(cond.CompoundConditions)
		if total == 0 {
			return true
		}
		completed := false
		for i := range cond.SimpleConditions {
			if evalSimpleCondition(link, &cond.SimpleConditions[i], trigger, state.addressing, latch, group+"/s"+strconv.Itoa(i)) {
				if latch.mark(link.ref, group, "s"+strconv.Itoa(i), total) {
					completed = true
				}
			}
		}
		for i := range cond.CompoundConditions {
			if evalCompoundCondition(link, &cond.CompoundConditions[i], trigger, state, latch, group+"/c"+strconv.Itoa(i)) {
				if latch.mark(link.ref, group, "c"+strconv.Itoa(i), total) {
					completed = true
				}
			}
		}
		return completed
	case document.OperatorOr:
		for i := range cond.SimpleConditions {
			if evalSimpleCondition(link, &cond.SimpleConditions[i], trigger, state.addressing, latch, group+"/s"+strconv.Itoa(i)) {
				return true
			}
		}
		for i := range cond.CompoundConditions {
			if evalCompoundCondition(link, &cond.CompoundConditions[i], trigger, state, latch, group+"/c"+strconv.Itoa(i)) {
				return true
			}
		}
		for i := range cond.AssessmentStatements {
			if evalAssessmentStatement(&cond.AssessmentStatements[i], link, state) == truthTrue {
				return true
			}
		}
		for i := range cond.CompoundStatements {
			if evalCompoundStatement(&cond.CompoundStatements[i], link, state) == truthTrue {
				return true
			}
		}
		return false
	}
	return false
}

type truth uint8

const (
	truthUnknown truth = iota
	truthFalse
	truthTrue
)

func compared(a string, present bool, b string, otherPresent bool, comparator string) truth {
	if !present || !otherPresent {
		return truthUnknown
	}
	if document.Compare(a, b, comparator) {
		return truthTrue
	}
	return truthFalse
}

func evalAssessmentStatement(as *document.AssessmentStatement, link preparedLink, state reader) truth {
	if len(as.AttributeAssessments) == 1 && len(as.ValueAssessment) == 1 {
		value, present := lookupAttributeValue(as.AttributeAssessments[0], link, state)
		return compared(value, present, as.ValueAssessment[0].Value, true, as.Comparator)
	}
	if len(as.AttributeAssessments) == 2 {
		value, present := lookupAttributeValue(as.AttributeAssessments[0], link, state)
		other, otherPresent := lookupAttributeValue(as.AttributeAssessments[1], link, state)
		return compared(value, present, other, otherPresent, as.Comparator)
	}
	return truthUnknown
}

func evalCompoundStatement(cs *document.CompoundStatement, link preparedLink, state reader) truth {
	result := truthTrue
	decisive := truthFalse
	if cs.Operator == document.OperatorOr {
		result, decisive = truthFalse, truthTrue
	}
	combine := func(value truth) {
		if cs.IsNegated == "true" && value != truthUnknown {
			if value == truthTrue {
				value = truthFalse
			} else {
				value = truthTrue
			}
		}
		if value == decisive || result == decisive {
			result = decisive
		} else if value == truthUnknown {
			result = truthUnknown
		}
	}
	for i := range cs.AssessmentStatements {
		combine(evalAssessmentStatement(&cs.AssessmentStatements[i], link, state))
	}
	for i := range cs.CompoundStatements {
		combine(evalCompoundStatement(&cs.CompoundStatements[i], link, state))
	}
	return result
}

type reader struct {
	Reader
	addressing document.Addressing
}

func lookupAttributeValue(aa document.AttributeAssessment, link preparedLink, state reader) (string, bool) {
	for i, b := range link.Binds {
		if b.Role != aa.Role {
			continue
		}
		a, addressed := link.addressedAnchor(i, state.addressing)
		if !addressed {
			return "", false
		}

		eventType := aa.EventType
		if eventType == "" {
			eventType = document.EventTypeAttribution
		}
		attrType := aa.AttributeType
		if attrType == "" {
			attrType = document.AttributeTypeNodeProperty
			if eventType == document.EventTypeSelection {
				attrType = document.AttributeTypeOccurrences
			}
		}

		switch attrType {
		case document.AttributeTypeNodeProperty:
			return state.AssessedProperty(a), true
		case document.AttributeTypeOccurrences, document.AttributeTypeRepetitions:
			key := link.bindParams(i).substitute(aa.Key)
			n := state.OccurrencesOfEvent(a.Node().Path, document.EventKey{Anchor: a.Anchor(), EventType: eventType, Key: key})
			if attrType == document.AttributeTypeRepetitions && n > 0 {
				n--
			}
			return strconv.Itoa(n), true
		case document.AttributeTypeState:
			key := link.bindParams(i).substitute(aa.Key)
			return state.StateOfEvent(a.Node().Path, document.EventKey{Anchor: a.Anchor(), EventType: eventType, Key: key}).NCLName(), true
		}
		return "", false
	}
	return "", false
}
