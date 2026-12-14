<?xml version="1.0" encoding="UTF-8"?>
<!-- Focus and Selection Feature bundle: Focus by focusIndex and move* (A.3.13 p.140),
     Selection by ENTER (A.3.13 p.141) and keys on Presented media (A.3.18 Table A.29). -->
<ncl id="e2eFocus" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="topLeftRegion" left="5%" top="5%" width="40%" height="40%" zIndex="1" />
            <region id="topRightRegion" left="55%" top="5%" width="40%" height="40%" zIndex="1" />
            <region id="bottomLeftRegion" left="5%" top="55%" width="25%" height="40%" zIndex="1" />
            <region id="bottomMiddleRegion" left="37%" top="55%" width="25%" height="40%" zIndex="1" />
            <region id="bottomRightRegion" left="70%" top="55%" width="25%" height="40%" zIndex="1" />
            <region id="centreRegion" left="35%" top="30%" width="30%" height="30%" zIndex="2" />
        </regionBase>
        <descriptorBase>
            <!-- A white highlight, as the default blue is lost round IMAGE 2. -->
            <descriptor id="descRed" focusBorderColor="white" region="topLeftRegion" focusIndex="1" moveRight="2" moveDown="3" />
            <descriptor id="descBlue" focusBorderColor="white" region="topRightRegion" focusIndex="2" moveLeft="1" selBorderColor="yellow" />
            <!-- green and purple repeat focusIndex 3; green, first in document order, keeps it (wire-contract.md). -->
            <descriptor id="descGreen" focusBorderColor="white" region="bottomLeftRegion" focusIndex="3" moveUp="1" />
            <descriptor id="descPurple" focusBorderColor="white" region="bottomMiddleRegion" focusIndex="3" moveUp="1" />
            <!-- No focusIndex: orange and teal never take Focus (A.3.13 p.140). -->
            <descriptor id="descOrange" region="bottomRightRegion" />
            <descriptor id="descTeal" region="centreRegion" />
        </descriptorBase>
        <connectorBase>
            <!-- No key: only the activation key on the media in Focus selects it (wire-contract.md). -->
            <causalConnector id="onSelectionStart">
                <simpleCondition role="onSelection" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onRedStart">
                <simpleCondition role="onSelection" key="RED" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="onGreenStop">
                <simpleCondition role="onSelection" key="GREEN" />
                <simpleAction role="stop" />
            </causalConnector>
            <causalConnector id="onBlueStop">
                <simpleCondition role="onSelection" key="BLUE" />
                <simpleAction role="stop" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pRed" component="red" />
        <port id="pBlue" component="blue" />
        <port id="pGreen" component="green" />
        <port id="pPurple" component="purple" />
        <media id="red" src="shared/image-1.png" descriptor="descRed" />
        <media id="blue" src="shared/image-2.png" descriptor="descBlue" />
        <media id="green" src="shared/image-3.png" descriptor="descGreen" />
        <media id="purple" src="shared/image-4.png" descriptor="descPurple" />
        <media id="orange" src="shared/image-5.png" descriptor="descOrange" />
        <media id="teal" src="shared/image-6.png" descriptor="descTeal" />

        <!-- ENTER on blue in Focus starts orange (A.3.13 p.141). -->
        <link id="lBlueSelected" xconnector="onSelectionStart">
            <bind role="onSelection" component="blue" />
            <bind role="start" component="orange" />
        </link>
        <!-- RED reaches green, Presented but not in Focus (A.3.18 Table A.29). -->
        <link id="lKeyRedOnGreen" xconnector="onRedStart">
            <bind role="onSelection" component="green" />
            <bind role="start" component="teal" />
        </link>
        <!-- GREEN stops green, so purple holds focusIndex 3. -->
        <link id="lKeyGreenOnRed" xconnector="onGreenStop">
            <bind role="onSelection" component="red" />
            <bind role="stop" component="green" />
        </link>
        <!-- BLUE stops red, so Focus on red is lost. -->
        <link id="lKeyBlueOnRed" xconnector="onBlueStop">
            <bind role="onSelection" component="red" />
            <bind role="stop" component="red" />
        </link>
    </body>
</ncl>
