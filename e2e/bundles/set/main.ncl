<?xml version="1.0" encoding="UTF-8"?>
<!-- Property assignment Feature bundle: the set role on an attribution event (A.3.9 p.132 Table A.26),
     assigning the embedded properties left, top, width, height and visible (A.3.6 p.119, A.3.7 p.122
     Table A.21), at once and over a duration (A.3.14 pp.141-142), and the List properties location, size and
     bounds, assigned and authored as one NCL list (A.3.6 p.119, A.3.2 "NCL list"); and a link reading a
     property's Initial value from the region or a <descriptorParam> (A.3.6 p.119, A.3.7 p.123); and a set
     bound to a context's <port> that maps a media's property (A.3.6 p.118, A.3.9 p.132). -->
<ncl id="e2eSet" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="topFirstRegion" left="2%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topMiddleRegion" left="26%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topLastRegion" left="76%" top="10%" width="22%" height="38%" zIndex="1" />
            <region id="bottomFirstRegion" left="2%" top="55%" width="22.5%" height="38%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descRed" region="topFirstRegion" />
            <descriptor id="descOrange" region="topMiddleRegion" />
            <descriptor id="descBlue" region="topLastRegion" />
            <descriptor id="descGreen" region="bottomFirstRegion" />
            <!-- A <descriptorParam> takes precedence over the region: purple's left is 26%, not 2% (A.3.7 p.123). -->
            <descriptor id="descPurple" region="bottomFirstRegion">
                <descriptorParam name="left" value="26%" />
            </descriptor>
        </descriptorBase>
        <connectorBase>
            <!-- Each set takes $value from its link's linkParam or its bind's bindParam (A.3.8 p.124, A.3.9 p.132).
                 max="unbounded" lets one set role bind two properties, with the qualifier it then needs (A.3.9 p.133). -->
            <causalConnector id="onRedSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="RED" />
                <simpleAction role="set" value="$value" max="unbounded" qualifier="seq" />
            </causalConnector>
            <causalConnector id="onGreenSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="GREEN" />
                <simpleAction role="set" value="$value" max="unbounded" qualifier="seq" />
            </causalConnector>
            <causalConnector id="onYellowSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="YELLOW" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="on2Set">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="2" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="on1Set">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="1" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="on3Set">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="3" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="on4Set">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="4" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="on7Set">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="7" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <!-- 5 and 6 start a media only when the tested property reads the value its link names; a
                 valueAssessment is compared as written (A.3.9 pp.127-128). -->
            <causalConnector id="on5IfLeftIs2PercentStart">
                <compoundCondition operator="and">
                    <simpleCondition role="onSelection" key="5" />
                    <assessmentStatement comparator="eq">
                        <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty" />
                        <valueAssessment value="2%" />
                    </assessmentStatement>
                </compoundCondition>
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="on6IfLeftIs26PercentStart">
                <compoundCondition operator="and">
                    <simpleCondition role="onSelection" key="6" />
                    <assessmentStatement comparator="eq">
                        <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty" />
                        <valueAssessment value="26%" />
                    </assessmentStatement>
                </compoundCondition>
                <simpleAction role="start" />
            </causalConnector>
            <!-- duration="2s" spreads the assignment over 2 s, linearly as by defaults to "indefinite" (A.3.14 pp.141-142). -->
            <causalConnector id="onBlueSetIn2s">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="BLUE" />
                <simpleAction role="set" value="$value" duration="2s" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pRed" component="red" />
        <port id="pBlue" component="blue" />
        <port id="pCard" component="card" />
        <!-- red is the media every key link selects and every set assigns, Presented from the start (A.3.18 Table A.29).
             An embedded property used in a link is declared as a <property>, its value still from the region (A.3.6 p.119). -->
        <media id="red" src="shared/image-1.png" descriptor="descRed">
            <property name="left" />
            <property name="top" />
            <property name="width" />
            <property name="height" />
            <property name="visible" />
            <property name="location" />
            <property name="size" />
            <property name="bounds" />
        </media>
        <!-- blue's authored bounds moves it from its region's top right to the bottom right; a <property>
             takes precedence over the region (A.3.6 p.119, A.3.7 p.123). -->
        <media id="blue" src="shared/image-2.png" descriptor="descBlue">
            <property name="bounds" value="76%, 55%, 22%, 38%" />
        </media>
        <!-- green and purple sit bottom left and start only through the links that read a left they never set. -->
        <media id="green" src="shared/image-3.png" descriptor="descGreen" />
        <media id="purple" src="shared/image-4.png" descriptor="descPurple">
            <property name="left" />
        </media>
        <!-- card shows orange top middle; its port pOrangeLeft maps orange's left, so a bind naming
             card.pOrangeLeft addresses orange.left (A.3.6 p.118, Conformance A.4.2/addressing). -->
        <context id="card">
            <port id="pOrange" component="orange" />
            <port id="pOrangeLeft" component="orange" interface="left" />
            <media id="orange" src="shared/image-5.png" descriptor="descOrange">
                <property name="left" />
            </media>
        </context>

        <!-- Position: RED moves red from the top left to left=51% top=55%, the bottom right quarter (Table A.21 p.122). -->
        <link id="lKeyRedMovesRed" xconnector="onRedSet">
            <bind role="onSelection" component="red" />
            <bind role="set" component="red" interface="left">
                <bindParam name="value" value="51%" />
            </bind>
            <bind role="set" component="red" interface="top">
                <bindParam name="value" value="55%" />
            </bind>
        </link>

        <!-- Size: GREEN grows red from 22.5% by 38% to 47% by 83%, its top left corner kept (Table A.21 p.122). -->
        <link id="lKeyGreenGrowsRed" xconnector="onGreenSet">
            <bind role="onSelection" component="red" />
            <bind role="set" component="red" interface="width">
                <bindParam name="value" value="47%" />
            </bind>
            <bind role="set" component="red" interface="height">
                <bindParam name="value" value="83%" />
            </bind>
        </link>

        <!-- Visibility: YELLOW hides red and 2 shows it again, red Presented throughout (Table A.21 p.122). -->
        <link id="lKeyYellowHidesRed" xconnector="onYellowSet">
            <linkParam name="value" value="false" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="red" interface="visible" />
        </link>
        <link id="lKey2ShowsRed" xconnector="on2Set">
            <linkParam name="value" value="true" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="red" interface="visible" />
        </link>

        <!-- Animation: BLUE slides red right to left=51% over 2 s (A.3.14 pp.141-142). -->
        <link id="lKeyBlueSlidesRedIn2s" xconnector="onBlueSetIn2s">
            <linkParam name="value" value="51%" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="red" interface="left" />
        </link>

        <!-- List properties: 1 moves red by location, 3 resizes it by size, 4 does both by bounds, each one
             assignment of its members in order (A.3.6 p.119). -->
        <link id="lKey1LocatesRed" xconnector="on1Set">
            <linkParam name="value" value="51%,55%" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="red" interface="location" />
        </link>
        <link id="lKey3SizesRed" xconnector="on3Set">
            <linkParam name="value" value="47%,83%" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="red" interface="size" />
        </link>
        <link id="lKey4BoundsRed" xconnector="on4Set">
            <linkParam name="value" value="26%,30%,47%,60%" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="red" interface="bounds" />
        </link>

        <!-- Initial values: 5 starts green only if red's left reads 2%, which only topFirstRegion gives,
             as red's <property name="left"> has no value (A.3.6 p.119). -->
        <link id="lKey5IfRedLeftFromRegionStartsGreen" xconnector="on5IfLeftIs2PercentStart">
            <bind role="onSelection" component="red" />
            <bind role="tested" component="red" interface="left" />
            <bind role="start" component="green" />
        </link>
        <!-- 6 starts purple only if its left reads 26%, its <descriptorParam> over its region's 2% (A.3.7 p.123). -->
        <link id="lKey6IfPurpleLeftFromDescriptorParamStartsPurple" xconnector="on6IfLeftIs26PercentStart">
            <bind role="onSelection" component="red" />
            <bind role="tested" component="purple" interface="left" />
            <bind role="start" component="purple" />
        </link>

        <!-- Through a port: 7 moves orange right to left=51% by setting card's port pOrangeLeft, which
             assigns the property the port maps, not one of card (A.3.6 p.118, A.3.9 p.132). -->
        <link id="lKey7MovesOrangeThroughCard" xconnector="on7Set">
            <linkParam name="value" value="51%" />
            <bind role="onSelection" component="red" />
            <bind role="set" component="card" interface="pOrangeLeft" />
        </link>
    </body>
</ncl>
