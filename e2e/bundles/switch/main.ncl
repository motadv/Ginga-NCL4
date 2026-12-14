<?xml version="1.0" encoding="UTF-8"?>
<!-- Switch Feature bundle: a <switch> choosing its member by a <bindRule> whose rule reads a settings
     property (A.3.10 p.135), resolved until the end of its presentation and resolved again on its next
     start (A.3.10 p.136), the settings property changed at runtime by a set (A.3.9 p.132 Table A.26). -->
<ncl id="e2eSwitch" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="topFirstRegion" left="2%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topFourthRegion" left="75.5%" top="10%" width="22.5%" height="38%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <!-- Both switch members share one region, so the switch's choice is what stands top left (A.3.7 p.120). -->
            <descriptor id="descRed" region="topFirstRegion" />
            <descriptor id="descBlue" region="topFirstRegion" />
            <descriptor id="descGreen" region="topFourthRegion" />
        </descriptorBase>
        <ruleBase>
            <!-- A rule's var is a property of the settings node (A.3.10 p.135). -->
            <rule id="rLangPt" var="lang" comparator="eq" value="pt" />
            <rule id="rLangEn" var="lang" comparator="eq" value="en" />
        </ruleBase>
        <connectorBase>
            <causalConnector id="onRedSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="RED" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="onGreenStop">
                <simpleCondition role="onSelection" key="GREEN" />
                <simpleAction role="stop" />
            </causalConnector>
            <causalConnector id="onYellowStart">
                <simpleCondition role="onSelection" key="YELLOW" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pGreen" component="green" />
        <port id="pImageSwitch" component="imageSwitch" />
        <!-- The settings node holds lang, the variable both rules read; it starts at pt and may change during the presentation (A.3.5 p.112, A.3.10 p.135). -->
        <media id="settings" type="application/x-ginga-settings">
            <property name="lang" value="pt" />
        </media>
        <!-- green is the media every key link is bound to, Presented throughout, so keys reach the links
             while the switch is stopped (A.3.18 Table A.29). -->
        <media id="green" src="shared/image-3.png" descriptor="descGreen" />

        <!-- The bindRule whose rule holds picks the member: red for pt, blue for en (A.3.10 p.135). -->
        <switch id="imageSwitch">
            <bindRule rule="rLangPt" constituent="red" />
            <bindRule rule="rLangEn" constituent="blue" />
            <media id="red" src="shared/image-1.png" descriptor="descRed" />
            <media id="blue" src="shared/image-2.png" descriptor="descBlue" />
        </switch>

        <!-- RED sets lang to en while the switch is resolved (A.3.9 p.132 Table A.26, A.3.10 p.136). -->
        <link id="lKeyRedSetsLangEn" xconnector="onRedSet">
            <linkParam name="value" value="en" />
            <bind role="onSelection" component="green" />
            <bind role="set" component="settings" interface="lang" />
        </link>
        <!-- GREEN stops the switch, ending its presentation and so its resolution (A.3.10 p.136). -->
        <link id="lKeyGreenStopsSwitch" xconnector="onGreenStop">
            <bind role="onSelection" component="green" />
            <bind role="stop" component="imageSwitch" />
        </link>
        <!-- YELLOW starts the switch again, evaluating its rules anew (A.3.10 p.136). -->
        <link id="lKeyYellowStartsSwitch" xconnector="onYellowStart">
            <bind role="onSelection" component="green" />
            <bind role="start" component="imageSwitch" />
        </link>
    </body>
</ncl>
