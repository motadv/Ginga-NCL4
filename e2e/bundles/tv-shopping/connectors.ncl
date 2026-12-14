<?xml version="1.0" encoding="UTF-8"?>
<!-- The connectors main.ncl imports as conn#id (A.3.12 p.137). Each is named after its condition, then its
     actions in the order they run; a key comes in as the key parameter (A.3.9 pp.125-133). -->
<ncl id="tvShoppingConnectors" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <connectorBase>
            <!-- Time and natural ends. -->
            <causalConnector id="onBeginStartSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onBegin" />
                <compoundAction operator="seq">
                    <simpleAction role="start" />
                    <simpleAction role="set" value="$value" />
                </compoundAction>
            </causalConnector>
            <!-- Holds when any of the binds playing onEnd ends (A.3.9 p.133). -->
            <causalConnector id="onAnyEndStop">
                <simpleCondition role="onEnd" max="unbounded" qualifier="or" />
                <simpleAction role="stop" />
            </causalConnector>
            <causalConnector id="onEndStart">
                <simpleCondition role="onEnd" />
                <simpleAction role="start" />
            </causalConnector>

            <!-- Animation: a set with a duration moves a property over 1 s (A.3.14 pp.141-142). -->
            <causalConnector id="onBeginSetOver1s">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onBegin" />
                <simpleAction role="set" value="$value" duration="1s" />
            </causalConnector>
            <causalConnector id="onEndSetOver1s">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onEnd" />
                <simpleAction role="set" value="$value" duration="1s" />
            </causalConnector>

            <!-- Keys. With no key, only ENTER on the media in Focus selects it (A.3.13 p.141). -->
            <causalConnector id="onSelectionSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="onKeyStartStop">
                <connectorParam name="key" type="string" />
                <simpleCondition role="onSelection" key="$key" />
                <compoundAction operator="seq">
                    <simpleAction role="start" />
                    <simpleAction role="stop" />
                </compoundAction>
            </causalConnector>
            <causalConnector id="onKeyStop">
                <connectorParam name="key" type="string" />
                <simpleCondition role="onSelection" key="$key" />
                <simpleAction role="stop" />
            </causalConnector>

            <!-- Keys that ask a property first, compared as written (A.3.9 pp.127-128). The set copies the
                 value of the property bound to the source role (A.3.9 p.132). -->
            <causalConnector id="onKeyIfTrueStart">
                <connectorParam name="key" type="string" />
                <compoundCondition operator="and">
                    <simpleCondition role="onSelection" key="$key" />
                    <assessmentStatement comparator="eq">
                        <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty" />
                        <valueAssessment value="true" />
                    </assessmentStatement>
                </compoundCondition>
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onKeyIfFalseStartSet">
                <connectorParam name="key" type="string" />
                <compoundCondition operator="and">
                    <simpleCondition role="onSelection" key="$key" />
                    <assessmentStatement comparator="eq">
                        <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty" />
                        <valueAssessment value="false" />
                    </assessmentStatement>
                </compoundCondition>
                <compoundAction operator="seq">
                    <simpleAction role="start" />
                    <simpleAction role="set" value="$source" />
                </compoundAction>
            </causalConnector>
        </connectorBase>
    </head>
    <body />
</ncl>
