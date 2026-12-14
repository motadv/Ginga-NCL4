<?xml version="1.0" encoding="UTF-8"?>
<!-- Time anchor Feature bundle: temporal <area> anchors by begin and end (A.3.6 pp.117-118),
     links on their starts and stops (A.3.9 p.127 Table A.22, p.129 Table A.23), their monitoring by the player (A.4.2.1 pp.179-180),
     a start on an anchor, timed from the content shown (ADR main-player-timing), and a seek on a paused video
     holding the anchors the pause covers until the resume (A.4.2.11 p.184, #654). -->
<ncl id="e2eAnchor" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="videoARegion" left="5%" top="10%" width="40%" height="40%" zIndex="1" />
            <region id="videoAImageRegion" left="55%" top="10%" width="40%" height="40%" zIndex="1" />
            <region id="videoCRegion" left="5%" top="55%" width="40%" height="40%" zIndex="1" />
            <region id="videoCImageRegion" left="55%" top="55%" width="40%" height="40%" zIndex="1" />
            <!-- Over purple's region: videoB plays only in the Scenario that starts it. -->
            <region id="videoBRegion" left="55%" top="55%" width="40%" height="40%" zIndex="2" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descVideoA" region="videoARegion" />
            <!-- red and orange share a region, so orange replaces red where it stood. -->
            <descriptor id="descVideoAImage" region="videoAImageRegion" />
            <descriptor id="descVideoC" region="videoCRegion" />
            <descriptor id="descVideoCImage" region="videoCImageRegion" />
            <descriptor id="descVideoB" region="videoBRegion" />
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onBeginStart">
                <simpleCondition role="onBegin" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onEndStop">
                <simpleCondition role="onEnd" />
                <simpleAction role="stop" />
            </causalConnector>
            <causalConnector id="onEndStart">
                <simpleCondition role="onEnd" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onGreenStart">
                <simpleCondition role="onSelection" key="GREEN" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onRedPause">
                <simpleCondition role="onSelection" key="RED" />
                <simpleAction role="pause" />
            </causalConnector>
            <causalConnector id="onBlueSeekSegB">
                <simpleCondition role="onSelection" key="BLUE" />
                <simpleAction role="set" value="4" />
            </causalConnector>
            <causalConnector id="onYellowResume">
                <simpleCondition role="onSelection" key="YELLOW" />
                <simpleAction role="resume" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pVideoA" component="videoA" />
        <port id="pVideoC" component="videoC" />
        <!-- VIDEO A, 10 s: segA runs 2-4 s and segB 4-6 s, back to back (A.3.6 p.118, "<seconds>s"). -->
        <media id="videoA" src="shared/video-a.mp4" descriptor="descVideoA">
            <!-- currentTime carries BLUE's seek, past segA and onto segB's begin (A.4.2.11 p.184). -->
            <property name="currentTime" />
            <area id="segA" begin="2s" end="4s" />
            <area id="segB" begin="4s" end="6s" />
        </media>
        <!-- VIDEO C, 3 s, restarted at its end, so segLoop occurs on every play. -->
        <media id="videoC" src="shared/video-c.mp4" descriptor="descVideoC">
            <area id="segLoop" begin="1s" end="2s" />
        </media>
        <!-- VIDEO B, 10 s, started on segShown at 3 s while segRunning, 1.5-6 s, is in progress. -->
        <media id="videoB" src="shared/video-b.mp4" descriptor="descVideoB">
            <area id="segRunning" begin="1.5s" end="6s" />
            <area id="segShown" begin="3s" end="5s" />
        </media>
        <media id="red" src="shared/image-1.png" descriptor="descVideoAImage" />
        <media id="orange" src="shared/image-5.png" descriptor="descVideoAImage" />
        <media id="purple" src="shared/image-4.png" descriptor="descVideoCImage" />
        <media id="teal" src="shared/image-6.png" descriptor="descVideoAImage" />

        <!-- onBegin is segA's starts transition (A.3.9 p.129 Table A.23). -->
        <link id="lSegABeginsRed" xconnector="onBeginStart">
            <bind role="onBegin" component="videoA" interface="segA" />
            <bind role="start" component="red" />
        </link>
        <!-- onEnd is segA's stops transition, at its end time (A.3.9 p.129 Table A.23). -->
        <link id="lSegAEndsRed" xconnector="onEndStop">
            <bind role="onEnd" component="videoA" interface="segA" />
            <bind role="stop" component="red" />
        </link>
        <!-- segB begins where segA ends, so orange starts as red stops. -->
        <link id="lSegBBeginsOrange" xconnector="onBeginStart">
            <bind role="onBegin" component="videoA" interface="segB" />
            <bind role="start" component="orange" />
        </link>
        <!-- segB ends at 6 s, stopping orange (A.3.9 p.129 Table A.23). -->
        <link id="lSegBEndsOrange" xconnector="onEndStop">
            <bind role="onEnd" component="videoA" interface="segB" />
            <bind role="stop" component="orange" />
        </link>
        <!-- videoC's natural end restarts it, a new occurrence of its anchors (A.3.9 pp.126-127). -->
        <link id="lVideoCEndsVideoC" xconnector="onEndStart">
            <bind role="onEnd" component="videoC" />
            <bind role="start" component="videoC" />
        </link>
        <!-- onBegin of segLoop, on every play of videoC (A.3.9 p.129 Table A.23). -->
        <link id="lSegLoopBeginsPurple" xconnector="onBeginStart">
            <bind role="onBegin" component="videoC" interface="segLoop" />
            <bind role="start" component="purple" />
        </link>
        <!-- onEnd of segLoop stops purple, so the next occurrence can start it again (A.4.2.1 p.180). -->
        <link id="lSegLoopEndsPurple" xconnector="onEndStop">
            <bind role="onEnd" component="videoC" interface="segLoop" />
            <bind role="stop" component="purple" />
        </link>
        <!-- GREEN while videoA plays starts videoB on segShown, its Main event, from 3 s (A.4.2.1 p.179). -->
        <link id="lKeyGreenStartsVideoBOnSegShown" xconnector="onGreenStart">
            <bind role="onSelection" component="videoA" />
            <bind role="start" component="videoB" interface="segShown" />
        </link>
        <!-- segRunning is in progress at the Offset-time, so it goes occurring with no starts (A.4.2.1 p.179): teal never starts. -->
        <link id="lSegRunningBeginsTeal" xconnector="onBeginStart">
            <bind role="onBegin" component="videoB" interface="segRunning" />
            <bind role="start" component="teal" />
        </link>
        <!-- RED pauses videoA, holding its anchors (A.4.2.4 p.181). -->
        <link id="lKeyRedPausesVideoA" xconnector="onRedPause">
            <bind role="onSelection" component="videoA" />
            <bind role="pause" component="videoA" />
        </link>
        <!-- BLUE seeks the paused videoA to segB's begin, 4 s (A.4.2.11 p.184; Conformance seek/11-13, #654). -->
        <link id="lKeyBlueSeeksVideoAToSegB" xconnector="onBlueSeekSegB">
            <bind role="onSelection" component="videoA" />
            <bind role="set" component="videoA" interface="currentTime" />
        </link>
        <!-- YELLOW resumes videoA (A.4.2.5 p.182). -->
        <link id="lKeyYellowResumesVideoA" xconnector="onYellowResume">
            <bind role="onSelection" component="videoA" />
            <bind role="resume" component="videoA" />
        </link>
    </body>
</ncl>
