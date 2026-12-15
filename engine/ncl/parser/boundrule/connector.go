package boundrule

import (
	"fmt"
	"strconv"

	"ncl4/engine/ncl/diagnostic"
	"ncl4/engine/ncl/document"
)

// roles counts a set action's $anyName as a role, as a bind supplies the property it names (A.3.9 p.128).
func roles(c *document.CausalConnector) map[string]bool {
	roles := map[string]bool{}
	for _, sc := range conditions(c) {
		roles[sc.Role] = true
	}
	for _, sa := range actions(c) {
		roles[sa.Role] = true
		if eventType, _, ok := document.ResolveActionEvent(sa.EventType, sa.ActionType, sa.Role); ok && eventType == document.EventTypeAttribution {
			if name, ok := document.AnyNameRole(sa.Value); ok {
				roles[name] = true
			}
		}
	}
	var statements func(as []document.AssessmentStatement, cs []document.CompoundStatement)
	statements = func(as []document.AssessmentStatement, cs []document.CompoundStatement) {
		for _, a := range as {
			for _, aa := range a.AttributeAssessments {
				roles[aa.Role] = true
			}
		}
		for _, c := range cs {
			statements(c.AssessmentStatements, c.CompoundStatements)
		}
	}
	var compound func(c *document.CompoundCondition)
	compound = func(c *document.CompoundCondition) {
		statements(c.AssessmentStatements, c.CompoundStatements)
		for i := range c.CompoundConditions {
			compound(&c.CompoundConditions[i])
		}
	}
	compound(&c.CompoundCondition)
	delete(roles, "")
	return roles
}

func conditions(c *document.CausalConnector) []document.SimpleCondition {
	var all []document.SimpleCondition
	var walk func(c *document.CompoundCondition)
	walk = func(c *document.CompoundCondition) {
		all = append(all, c.SimpleConditions...)
		for i := range c.CompoundConditions {
			walk(&c.CompoundConditions[i])
		}
	}
	if c.SimpleCondition.Role != "" {
		all = append(all, c.SimpleCondition)
	}
	walk(&c.CompoundCondition)
	return all
}

func actions(c *document.CausalConnector) []document.SimpleAction {
	var all []document.SimpleAction
	var walk func(a *document.CompoundAction)
	walk = func(a *document.CompoundAction) {
		all = append(all, a.SimpleActions...)
		for i := range a.CompoundActions {
			walk(&a.CompoundActions[i])
		}
	}
	if c.SimpleAction.Role != "" {
		all = append(all, c.SimpleAction)
	}
	walk(&c.CompoundAction)
	return all
}

const unbounded = -1

type cardinality struct {
	role     string
	min, max int
}

// cardinalities reads a value the grammar refuses as not written, so a wrong min or max is reported once.
func cardinalities(c *document.CausalConnector) []cardinality {
	var all []cardinality
	add := func(role, min, max string) {
		cd := cardinality{role: role, min: 1, max: 1}
		if n, err := strconv.Atoi(min); err == nil && n >= 1 {
			cd.min = n
		}
		if max == "unbounded" {
			cd.max = unbounded
		} else if n, err := strconv.Atoi(max); err == nil && n >= 1 {
			cd.max = n
		}
		all = append(all, cd)
	}
	for _, sc := range conditions(c) {
		add(sc.Role, sc.Min, sc.Max)
	}
	for _, sa := range actions(c) {
		add(sa.Role, sa.Min, sa.Max)
	}
	return all
}

// interactionConditionRoles are Table A.29's roles (A.3.18 p.149); those the Engine does not reserve yet only warn.
var interactionConditionRoles = map[string]bool{
	document.RoleOnSelection: true, "onVoiceRecognition": true, "onFaceExpressionRecognition": true, document.RoleOnHandPoseRecognition: true,
	"onBeginEyeGaze": true, "onEndEyeGaze": true, "onAbortEyeGaze": true, "onBeginTouch": true, "onEndTouch": true,
}

func reservedCondition(role string) bool {
	_, _, reserved := document.ResolveConditionEvent("", "", role)
	return reserved
}

func reservedAction(role string) bool {
	_, _, reserved := document.ResolveActionEvent("", "", role)
	return reserved
}

func roleEvent(d input, report reporter) {
	eachLink(d, func(l *document.Link) {
		for _, sc := range conditions(l.Connector) {
			switch {
			case reservedCondition(sc.Role) || sc.EventType != "" && sc.Transition != "":
			case interactionConditionRoles[sc.Role]:
				report(sc.Place.Of("role"), diagnostic.RoleUnsupported, "simpleCondition.role",
					fmt.Sprintf("role %q is not supported yet, so its links never fire", sc.Role))
			default:
				report(sc.Place.Of("role"), diagnostic.RoleNeedsEvent, "simpleCondition.role",
					fmt.Sprintf("role %q is no reserved value, so its <simpleCondition> needs eventType and transition", sc.Role))
			}
		}
		for _, sa := range actions(l.Connector) {
			if !reservedAction(sa.Role) && (sa.EventType == "" || sa.ActionType == "") {
				report(sa.Place.Of("role"), diagnostic.RoleNeedsEvent, "simpleAction.role",
					fmt.Sprintf("role %q is no reserved value, so its <simpleAction> needs eventType and actionType", sa.Role))
			}
		}
	})
}
