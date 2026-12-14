<?xml version="1.0" encoding="UTF-8"?>
<!-- NCLua Feature bundle: an NCLua object's script run by the Engine's Imperative player (A.4.5 pp.187-188;
     ADR nclua, Conformance D.3/lua-state), its Lambda anchor driven from the document and by the script's own posts, so
     onBegin, onEnd and onAbort links fire on it (A.3.9 p.129 Table A.23; ABNT NBR 25608 D.3.2 pp.361-362,
     D.5.5 pp.385-386). luaAreas' <area> and <property> Events are driven both ways through the A.4.5 seam
     (A.4.5 pp.187-188, ADR nclua). luaSettings reads the settings node through the D.6 settings table
     (ABNT NBR 25608 D.6 p.416). luaEdits edits the running presentation by an edit event (D.5.6 p.386,
     ADR editing). A link's set takes its value from a property luaAreas computes (A.3.9 p.132), and a
     set made before luaAreas starts reaches its script once it runs (A.4.5 p.188). Every record a script
     posts out is on {doc}/<object>/posts (ADR nclua). -->
<ncl id="e2eNCLua" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="topFirstRegion" left="2%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topSecondRegion" left="26.5%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topThirdRegion" left="51%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topFourthRegion" left="75.5%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomFirstRegion" left="2%" top="55%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomSecondRegion" left="26.5%" top="55%" width="22.5%" height="38%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descRed" region="topFirstRegion" />
            <descriptor id="descBlue" region="topSecondRegion" />
            <descriptor id="descGreen" region="topThirdRegion" />
            <descriptor id="descPurple" region="topFourthRegion" />
            <descriptor id="descOrange" region="bottomFirstRegion" />
            <descriptor id="descTeal" region="bottomSecondRegion" />
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onBeginStart">
                <simpleCondition role="onBegin" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onEndStart">
                <simpleCondition role="onEnd" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onAbortStart">
                <simpleCondition role="onAbort" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onRedStart">
                <simpleCondition role="onSelection" key="RED" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onGreenStart">
                <simpleCondition role="onSelection" key="GREEN" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onYellowStart">
                <simpleCondition role="onSelection" key="YELLOW" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onBlueStart">
                <simpleCondition role="onSelection" key="BLUE" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="on1Start">
                <simpleCondition role="onSelection" key="1" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="on2Set">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="2" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="on6Start">
                <simpleCondition role="onSelection" key="6" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onEndAttributionStart">
                <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops" />
                <simpleAction role="start" />
            </causalConnector>
            <!-- 3 starts a media only when the tested property reads 14, compared as written (A.3.9 pp.127-128). -->
            <causalConnector id="on3IfIs14Start">
                <compoundCondition operator="and">
                    <simpleCondition role="onSelection" key="3" />
                    <assessmentStatement comparator="eq">
                        <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty" />
                        <valueAssessment value="14" />
                    </assessmentStatement>
                </compoundCondition>
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="on4Set">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="4" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="on5Start">
                <simpleCondition role="onSelection" key="5" />
                <simpleAction role="start" />
            </causalConnector>
            <!-- The set's value is read from the property bound to the total role (A.3.9 p.132). -->
            <causalConnector id="on7SetFromTotal">
                <simpleCondition role="onSelection" key="7" />
                <simpleAction role="set" value="$total" />
            </causalConnector>
            <!-- An attribution's end starts a media only when the tested property reads hello (A.3.9 pp.127-128). -->
            <causalConnector id="onEndAttributionIfIsHelloStart">
                <compoundCondition operator="and">
                    <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops" />
                    <assessmentStatement comparator="eq">
                        <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty" />
                        <valueAssessment value="hello" />
                    </assessmentStatement>
                </compoundCondition>
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pRed" component="red" />
        <!-- red is the media every key link is bound to, Presented from the start (A.3.18 Table A.29). It
             declares top for luaEdits' setPropertyValue, its value still from the region (Table A.38 p.175). -->
        <media id="red" src="shared/image-1.png" descriptor="descRed">
            <property name="top" />
        </media>
        <media id="blue" src="shared/image-2.png" descriptor="descBlue" />
        <media id="green" src="shared/image-3.png" descriptor="descGreen" />
        <media id="purple" src="shared/image-4.png" descriptor="descPurple" />
        <media id="orange" src="shared/image-5.png" descriptor="descOrange" />
        <media id="teal" src="shared/image-6.png" descriptor="descTeal" />
        <!-- Three NCLua objects with no region: each draws nothing and the Player shows nothing for it (ADR nclua). -->
        <media id="luaRuns" src="scripts/runs.lua" />
        <media id="luaEnds" src="scripts/ends.lua" />
        <media id="luaFails" src="scripts/fails.lua" />
        <!-- luaAreas' areas name parts of its code by label, and its properties a value it holds and a
             function it computes (A.4.5 p.187). It draws nothing either. -->
        <media id="luaAreas" src="scripts/areas.lua">
            <area id="menu" label="menu" />
            <area id="game" label="game" />
            <property name="score" value="0" />
            <property name="total" />
        </media>
        <!-- The settings node holds user.greeting, which only a link changes (A.3.5 p.112, D.6 p.416). -->
        <media id="settings" type="application/x-ginga-settings">
            <property name="user.greeting" value="hi" />
        </media>
        <!-- luaSettings posts the greeting it reads from settings into its own greeting property (D.6 p.416,
             D.5.5 p.386). It draws nothing either. -->
        <media id="luaSettings" src="scripts/settings.lua">
            <property name="greeting" />
        </media>
        <!-- luaEdits edits the presentation when it starts (D.5.6 p.386). It draws nothing either. -->
        <media id="luaEdits" src="scripts/edits.lua" />

        <!-- RED starts luaRuns; its Lambda anchor's starts transition starts blue (A.3.9 p.129 Table A.23). -->
        <link id="lKeyRedStartsLuaRuns" xconnector="onRedStart">
            <bind role="onSelection" component="red" />
            <bind role="start" component="luaRuns" />
        </link>
        <link id="lLuaRunsBeginsBlue" xconnector="onBeginStart">
            <bind role="onBegin" component="luaRuns" />
            <bind role="start" component="blue" />
        </link>

        <!-- GREEN starts luaEnds, whose script posts its own stop 1 s later: the natural end
             fires onEnd and starts green (A.4.5 p.187, ADR nclua). -->
        <link id="lKeyGreenStartsLuaEnds" xconnector="onGreenStart">
            <bind role="onSelection" component="red" />
            <bind role="start" component="luaEnds" />
        </link>
        <link id="lLuaEndsEndStartsGreen" xconnector="onEndStart">
            <bind role="onEnd" component="luaEnds" />
            <bind role="start" component="green" />
        </link>

        <!-- YELLOW starts luaFails, whose handler raises an uncaught error: the object aborts
             and onAbort starts purple (D.3.2 p.362, Conformance D.3/lua-state). -->
        <link id="lKeyYellowStartsLuaFails" xconnector="onYellowStart">
            <bind role="onSelection" component="red" />
            <bind role="start" component="luaFails" />
        </link>
        <link id="lLuaFailsAbortStartsPurple" xconnector="onAbortStart">
            <bind role="onAbort" component="luaFails" />
            <bind role="start" component="purple" />
        </link>

        <!-- BLUE starts luaAreas' menu area while luaAreas sleeps: the script loads and hears only menu's
             start, then posts menu's stop 0.5 s later, whose stops transition starts orange (A.4.5 p.188, ADR nclua). -->
        <link id="lKeyBlueStartsLuaAreasMenu" xconnector="onBlueStart">
            <bind role="onSelection" component="red" />
            <bind role="start" component="luaAreas" interface="menu" />
        </link>
        <link id="lLuaAreasMenuEndStartsOrange" xconnector="onEndStart">
            <bind role="onEnd" component="luaAreas" interface="menu" />
            <bind role="start" component="orange" />
        </link>

        <!-- 1 starts luaAreas, whose script starts its own game area: game's starts transition starts teal
             (A.4.5 p.187, ADR nclua). -->
        <link id="lKey1StartsLuaAreas" xconnector="on1Start">
            <bind role="onSelection" component="red" />
            <bind role="start" component="luaAreas" />
        </link>
        <link id="lLuaAreasGameBeginsTeal" xconnector="onBeginStart">
            <bind role="onBegin" component="luaAreas" interface="game" />
            <bind role="start" component="teal" />
        </link>

        <!-- 2 sets luaAreas' score to 9; the attribution occurs until the script posts its stop, whose stops
             transition starts blue (A.4.2.6 p.183, A.4.5 p.187, ADR nclua). -->
        <link id="lKey2SetsLuaAreasScore" xconnector="on2Set">
            <linkParam name="value" value="9" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="luaAreas" interface="score" />
        </link>
        <link id="lLuaAreasScoreEndStartsBlue" xconnector="onEndAttributionStart">
            <bind role="onEndAttribution" component="luaAreas" interface="score" />
            <bind role="start" component="blue" />
        </link>

        <!-- 3 starts green only if luaAreas' total reads 14: the Engine asks the script, which calls its
             total function, as the <property> holds no value (A.4.5 p.188, ADR nclua). -->
        <link id="lKey3IfTotalIs14StartsGreen" xconnector="on3IfIs14Start">
            <bind role="onSelection" component="red" />
            <bind role="tested" component="luaAreas" interface="total" />
            <bind role="start" component="green" />
        </link>

        <!-- 7 sets luaAreas' score to its total, a value only the script computes: the Engine asks the script for
             it, as total's <property> holds no value (A.3.9 p.132, A.4.5 p.188, ADR nclua). -->
        <link id="lKey7SetsLuaAreasScoreToTotal" xconnector="on7SetFromTotal">
            <bind role="onSelection" component="red" />
            <bind role="set" component="luaAreas" interface="score" />
            <bind role="total" component="luaAreas" interface="total" />
        </link>

        <!-- 4 sets the settings node's user.greeting to hello (A.3.9 p.132 Table A.26). -->
        <link id="lKey4SetsGreeting" xconnector="on4Set">
            <linkParam name="value" value="hello" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="settings" interface="user.greeting" />
        </link>
        <!-- 5 starts luaSettings; once the script ends the attribution of the greeting it read, orange starts
             only if that greeting is hello (A.3.9 pp.127-129, D.6 p.416). -->
        <link id="lKey5StartsLuaSettings" xconnector="on5Start">
            <bind role="onSelection" component="red" />
            <bind role="start" component="luaSettings" />
        </link>
        <link id="lLuaSettingsGreetingIsHelloStartsOrange" xconnector="onEndAttributionIfIsHelloStart">
            <bind role="onEndAttribution" component="luaSettings" interface="greeting" />
            <bind role="tested" component="luaSettings" interface="greeting" />
            <bind role="start" component="orange" />
        </link>

        <!-- 6 starts luaEdits, whose script sets red's top to 55% by an edit event: the edit's attribution is
             Commanded, so its stops transition starts purple (D.5.6 p.386, A.3.9 p.127, ADR editing). -->
        <link id="lKey6StartsLuaEdits" xconnector="on6Start">
            <bind role="onSelection" component="red" />
            <bind role="start" component="luaEdits" />
        </link>
        <link id="lRedTopSetStartsPurple" xconnector="onEndAttributionStart">
            <bind role="onEndAttribution" component="red" interface="top" />
            <bind role="start" component="purple" />
        </link>
    </body>
</ncl>
