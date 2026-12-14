<?xml version="1.0" encoding="UTF-8"?>
<!-- Links Feature bundle: links binding connector roles (A.3.8 p.124), chained by onBegin and onEnd
     (A.3.9 p.129 Table A.23), an action's delay (A.3.9 p.133) set by <linkParam> and by <bindParam>
     (A.3.8 p.124, A.3.9 p.134), and an onEnd that an abort does not satisfy (A.3.9 p.129 Table A.23). -->
<ncl id="e2eLink" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="topFirstRegion" left="2%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topSecondRegion" left="26.5%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topThirdRegion" left="51%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topFourthRegion" left="75.5%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomFirstRegion" left="2%" top="55%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomSecondRegion" left="26.5%" top="55%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomThirdRegion" left="51%" top="55%" width="22.5%" height="38%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descRed" region="topFirstRegion" />
            <descriptor id="descBlue" region="topSecondRegion" />
            <descriptor id="descGreen" region="topThirdRegion" />
            <descriptor id="descPurple" region="topFourthRegion" />
            <descriptor id="descVideoC" region="bottomFirstRegion" />
            <descriptor id="descOrange" region="bottomSecondRegion" />
            <descriptor id="descTeal" region="bottomThirdRegion" />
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
            <causalConnector id="onEndStop">
                <simpleCondition role="onEnd" />
                <simpleAction role="stop" />
            </causalConnector>
            <causalConnector id="onRedStart">
                <simpleCondition role="onSelection" key="RED" />
                <simpleAction role="start" />
            </causalConnector>
            <!-- max="unbounded" lets the one start role bind both videoC and orange, with the qualifier it then needs (A.3.9 p.133). -->
            <causalConnector id="onGreenStart">
                <simpleCondition role="onSelection" key="GREEN" />
                <simpleAction role="start" max="unbounded" qualifier="seq" />
            </causalConnector>
            <!-- The action's delay is the parameter actionDelay, as in the norm's example, here a duration string (A.3.9 p.134). -->
            <causalConnector id="onBlueStartDelayed">
                <connectorParam name="actionDelay" type="string" />
                <simpleCondition role="onSelection" key="BLUE" />
                <simpleAction role="start" delay="$actionDelay" />
            </causalConnector>
            <causalConnector id="onYellowStartDelayed">
                <connectorParam name="actionDelay" type="string" />
                <simpleCondition role="onSelection" key="YELLOW" />
                <simpleAction role="start" delay="$actionDelay" max="unbounded" qualifier="seq" />
            </causalConnector>
            <causalConnector id="on1Abort">
                <simpleCondition role="onSelection" key="1" />
                <simpleAction role="abort" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pRed" component="red" />
        <!-- red is the media every key link is bound to, Presented from the start (A.3.18 Table A.29). -->
        <media id="red" src="shared/image-1.png" descriptor="descRed" />
        <media id="blue" src="shared/image-2.png" descriptor="descBlue" />
        <media id="green" src="shared/image-3.png" descriptor="descGreen" />
        <media id="purple" src="shared/image-4.png" descriptor="descPurple" />
        <!-- VIDEO C, 3 s, so its natural end comes soon after GREEN (A.4.2.9 p.182). -->
        <media id="videoC" src="shared/video-c.mp4" descriptor="descVideoC" />
        <media id="orange" src="shared/image-5.png" descriptor="descOrange" />
        <media id="teal" src="shared/image-6.png" descriptor="descTeal" />

        <!-- onBegin chain: RED starts blue, blue's starts transition starts green, green's starts purple (A.3.9 p.129 Table A.23). -->
        <link id="lKeyRedStartsBlue" xconnector="onRedStart">
            <bind role="onSelection" component="red" />
            <bind role="start" component="blue" />
        </link>
        <link id="lBlueBeginsGreen" xconnector="onBeginStart">
            <bind role="onBegin" component="blue" />
            <bind role="start" component="green" />
        </link>
        <link id="lGreenBeginsPurple" xconnector="onBeginStart">
            <bind role="onBegin" component="green" />
            <bind role="start" component="purple" />
        </link>

        <!-- onEnd chain: GREEN starts videoC and orange, videoC's natural end stops orange,
             and orange's stops transition starts teal (A.3.9 p.129 Table A.23). -->
        <link id="lKeyGreenStartsVideoCAndOrange" xconnector="onGreenStart">
            <bind role="onSelection" component="red" />
            <bind role="start" component="videoC" />
            <bind role="start" component="orange" />
        </link>
        <link id="lVideoCEndStopsOrange" xconnector="onEndStop">
            <bind role="onEnd" component="videoC" />
            <bind role="stop" component="orange" />
        </link>
        <link id="lOrangeEndStartsTeal" xconnector="onEndStart">
            <bind role="onEnd" component="orange" />
            <bind role="start" component="teal" />
        </link>

        <!-- Link-level delay: the <linkParam> sets actionDelay, so BLUE starts purple 2 s later (A.3.8 p.124, A.3.9 p.133). -->
        <link id="lKeyBlueStartsPurpleIn2s" xconnector="onBlueStartDelayed">
            <linkParam name="actionDelay" value="2s" />
            <bind role="onSelection" component="red" />
            <bind role="start" component="purple" />
        </link>

        <!-- Bind delay: teal's <bindParam> replaces the <linkParam> for teal alone, so YELLOW starts
             orange 1 s later and teal 3 s later (A.3.8 p.124, Conformance A.3.9/links). -->
        <link id="lKeyYellowStartsOrangeIn1sTealIn3s" xconnector="onYellowStartDelayed">
            <linkParam name="actionDelay" value="1s" />
            <bind role="onSelection" component="red" />
            <bind role="start" component="orange" />
            <bind role="start" component="teal">
                <bindParam name="actionDelay" value="3s" />
            </bind>
        </link>

        <!-- 1 aborts red; onEnd is the stops transition and an abort is the aborts one,
             so lRedEndStartsGreen never fires (A.3.9 p.129 Table A.23). -->
        <link id="lKey1AbortsRed" xconnector="on1Abort">
            <bind role="onSelection" component="red" />
            <bind role="abort" component="red" />
        </link>
        <link id="lRedEndStartsGreen" xconnector="onEndStart">
            <bind role="onEnd" component="red" />
            <bind role="start" component="green" />
        </link>
    </body>
</ncl>
