<?xml version="1.0" encoding="UTF-8"?>
<!-- The deck's connectors, imported as conn#id by main.ncl and by every slide (A.3.12 p.137). -->
<ncl id="deckConnectors" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <connectorBase>
            <!-- Navigation: a named key on the current slide starts the next one and stops itself (A.3.9 Table A.29). -->
            <causalConnector id="onKeyStartStop">
                <connectorParam name="key" type="string" />
                <simpleCondition role="onSelection" key="$key" />
                <compoundAction operator="seq">
                    <simpleAction role="start" />
                    <simpleAction role="stop" />
                </compoundAction>
            </causalConnector>

            <!-- The counter: a slide's begin sets the counter's page (A.3.9 Table A.29). -->
            <causalConnector id="onBeginSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onBegin" />
                <simpleAction role="set" value="$value" />
            </causalConnector>

            <!-- The reveal: a key starts one media, then moves another's bounds over 1.5 s (A.3.14 pp.141-142). -->
            <causalConnector id="onKeyStartSetOver1500ms">
                <connectorParam name="key" type="string" />
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="$key" />
                <compoundAction operator="seq">
                    <simpleAction role="start" />
                    <simpleAction role="set" value="$value" duration="1.5s" />
                </compoundAction>
            </causalConnector>
        </connectorBase>
    </head>
    <body />
</ncl>
