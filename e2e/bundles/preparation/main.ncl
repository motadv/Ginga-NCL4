<?xml version="1.0" encoding="UTF-8"?>
<!-- Preparation Feature bundle: a media's preparation, explicit and implicit (A.3.9 p.124, A.4.2.1 p.179,
     A.4.2.10 pp.183-184), carried on the wire and completed on the Player's report that the
     content is loaded, or aborted on its report that it cannot be (ADR per-node-topics). -->
<ncl id="e2ePreparation" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="tealRegion" left="5%" top="10%" width="40%" height="40%" zIndex="1" />
            <region id="videoARegion" left="5%" top="10%" width="40%" height="40%" zIndex="1" />
            <region id="redRegion" left="55%" top="10%" width="40%" height="40%" zIndex="1" />
            <region id="videoBRegion" left="5%" top="55%" width="40%" height="40%" zIndex="1" />
            <region id="missingRegion" left="55%" top="55%" width="19%" height="40%" zIndex="1" />
            <region id="blueRegion" left="76%" top="55%" width="19%" height="40%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <!-- The descriptor places IMAGE 6 in the top-left region (A.3.7 p.123). -->
            <descriptor id="descTeal" region="tealRegion" />
            <descriptor id="descVideoA" region="videoARegion" />
            <descriptor id="descRed" region="redRegion" />
            <descriptor id="descVideoB" region="videoBRegion" />
            <descriptor id="descMissing" region="missingRegion" />
            <descriptor id="descBlue" region="blueRegion" />
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onBeginStartPreparation">
                <simpleCondition role="onBegin" />
                <simpleAction role="startPreparation" />
            </causalConnector>
            <causalConnector id="onEndPreparationStart">
                <simpleCondition role="onEndPreparation" />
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
            <causalConnector id="onAbortPreparationStart">
                <simpleCondition role="onAbortPreparation" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pTeal" component="teal" />
        <!-- The port starts teal (A.3.6 p.118), whose presentation drives the preparation and key links. -->
        <media id="teal" src="shared/image-6.png" descriptor="descTeal" />
        <!-- VIDEO A, 10 s, prepared and never presented. -->
        <media id="videoA" src="shared/video-a.mp4" descriptor="descVideoA" />
        <!-- VIDEO B, 10 s, started bare, so its preparation is implicit (A.4.2.1 p.179). -->
        <media id="videoB" src="shared/video-b.mp4" descriptor="descVideoB" />
        <media id="red" src="shared/image-1.png" descriptor="descRed" />
        <!-- An image whose content does not exist: the Player cannot load it (A.4.2.1 p.179). -->
        <media id="missing" src="shared/missing.png" descriptor="descMissing" />
        <media id="blue" src="shared/image-2.png" descriptor="descBlue" />

        <!-- startPreparation loads videoA without presenting it (A.3.9 p.132 Table A.26). -->
        <link id="lTealBeginsPrepareVideoA" xconnector="onBeginStartPreparation">
            <bind role="onBegin" component="teal" />
            <bind role="startPreparation" component="videoA" />
        </link>
        <!-- onEndPreparation is the preparation's stops (A.3.9 p.129 Table A.23), on the Player's report (ADR per-node-topics). -->
        <link id="lVideoAPreparedStartsRed" xconnector="onEndPreparationStart">
            <bind role="onEndPreparation" component="videoA" />
            <bind role="start" component="red" />
        </link>
        <!-- GREEN while teal is presented starts videoB (A.3.18 Table A.29). -->
        <link id="lKeyGreenStartsVideoB" xconnector="onGreenStart">
            <bind role="onSelection" component="teal" />
            <bind role="start" component="videoB" />
        </link>
        <!-- YELLOW while teal is presented starts missing (A.3.18 Table A.29). -->
        <link id="lKeyYellowStartsMissing" xconnector="onYellowStart">
            <bind role="onSelection" component="teal" />
            <bind role="start" component="missing" />
        </link>
        <!-- onAbortPreparation is the preparation's aborts (A.3.9 p.129 Table A.23), on the Player's report of a failed load (ADR per-node-topics). -->
        <link id="lMissingAbortedStartsBlue" xconnector="onAbortPreparationStart">
            <bind role="onAbortPreparation" component="missing" />
            <bind role="start" component="blue" />
        </link>
    </body>
</ncl>
