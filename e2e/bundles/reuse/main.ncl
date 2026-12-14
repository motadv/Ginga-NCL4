<?xml version="1.0" encoding="UTF-8"?>
<!-- Reuse Feature bundle: a media reused by refer (A.3.12 p.139). An instSame Referrer and its
     Referent are one Presentation instance, started together and shown as one object named by the
     Referent (A.3.12 p.139, Conformance A.3.12/reuse-instance); the members that start it give its
     starting values (A.3.6 p.118, A.3.12 p.139, Conformance A.3.12/reuse-property); a new Referrer is a presentation of its own (A.3.12 p.139). -->
<ncl id="e2eReuse" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="topFirstRegion" left="2%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topSecondRegion" left="26.5%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomFirstRegion" left="2%" top="55%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomFourthRegion" left="75.5%" top="55%" width="22.5%" height="38%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descRed" region="topFirstRegion" />
            <descriptor id="descBlue" region="topSecondRegion" />
            <descriptor id="descGreen" region="bottomFirstRegion" />
            <descriptor id="descOrange" region="bottomFourthRegion" />
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onBeginStart">
                <simpleCondition role="onBegin" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <!-- No port names red, blue or green: each Referent is presented only through its Referrers. -->
        <port id="pRedAgain" component="redAgain" />
        <port id="pBlueAgain" component="blueAgain" />
        <port id="pGreenAgain" component="greenAgain" />

        <!-- red's group: the Referent red and its instSame Referrer redAgain/reusedRed (A.3.12 p.139). -->
        <media id="red" src="shared/image-1.png" descriptor="descRed" />
        <context id="redAgain">
            <port id="pReusedRed" component="reusedRed" />
            <media id="reusedRed" refer="red" instance="instSame" />
        </context>
        <media id="orange" src="shared/image-5.png" descriptor="descOrange" />
        <!-- red's own begin, notified when its Referrer's start pulls it in (A.3.12 p.139, Conformance A.3.12/reuse-instance). -->
        <link id="lRedBeginsOrange" xconnector="onBeginStart">
            <bind role="onBegin" component="red" />
            <bind role="start" component="orange" />
        </link>

        <!-- blue's group: the Referent's top wins over its member's, and the member adds left
             (A.3.6 p.118, A.3.12 p.139, Conformance A.3.12/reuse-property). -->
        <media id="blue" src="shared/image-2.png" descriptor="descBlue">
            <property name="top" value="20%" />
        </media>
        <context id="blueAgain">
            <port id="pReusedBlue" component="reusedBlue" />
            <media id="reusedBlue" refer="blue" instance="instSame">
                <!-- Ignored: blue declares top (A.3.12 p.139). -->
                <property name="top" value="55%" />
                <property name="left" value="51%" />
            </media>
        </context>

        <!-- green's new Referrer: instance defaults to "new", so it is presented alone (A.3.12 p.139). -->
        <media id="green" src="shared/image-3.png" descriptor="descGreen" />
        <context id="greenAgain">
            <port id="pReusedGreen" component="reusedGreen" />
            <media id="reusedGreen" refer="green" />
        </context>
    </body>
</ncl>
