<?xml version="1.0" encoding="UTF-8"?>
<!-- The connectors main.ncl imports as conn#id (A.3.12 p.137). Each is named after its condition,
     then its action; a key comes in as the key parameter (A.3.9 pp.125-133). -->
<ncl id="tvPollConnectors" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <connectorBase>
            <!-- The show's question anchor starts the poll. -->
            <causalConnector id="onBeginStart">
                <simpleCondition role="onBegin" />
                <simpleAction role="start" />
            </causalConnector>
            <!-- The show's question anchor ends the poll. -->
            <causalConnector id="onEndStop">
                <simpleCondition role="onEnd" />
                <simpleAction role="stop" />
            </causalConnector>
            <!-- A key on the presented card starts the reply it names (A.3.18 Table A.29). -->
            <causalConnector id="onKeyStart">
                <connectorParam name="key" type="string" />
                <simpleCondition role="onSelection" key="$key" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body />
</ncl>
