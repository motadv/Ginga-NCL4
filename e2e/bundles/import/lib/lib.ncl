<?xml version="1.0" encoding="UTF-8"?>
<!-- The Imported document of the Import Feature bundle: bases and a <body> that main.ncl reaches through
     its Alias lib (A.3.12 p.138). Its srcs resolve against this document (A.3.5 p.111, Conformance A.3.12/import). -->
<ncl id="e2eImportLib" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="topFirstRegion" left="2%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topSecondRegion" left="26.5%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomFirstRegion" left="2%" top="55%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomSecondRegion" left="26.5%" top="55%" width="22.5%" height="38%" zIndex="1" />
            <region id="bottomThirdRegion" left="51%" top="55%" width="22.5%" height="38%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descPurple" region="topFirstRegion" />
            <!-- Used by no media here: an importer names it alias#descBlue (A.3.12 p.138). -->
            <descriptor id="descBlue" region="topSecondRegion" />
            <!-- teal and green stand side by side, bottom left. -->
            <descriptor id="descTeal" region="bottomFirstRegion" />
            <descriptor id="descGreen" region="bottomSecondRegion" />
            <descriptor id="descOrange" region="bottomThirdRegion" />
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onBeginStart">
                <simpleCondition role="onBegin" />
                <simpleAction role="start" />
            </causalConnector>
            <!-- Used by no link here: an importer names it alias#onBlueStart (A.3.12 p.138). -->
            <causalConnector id="onBlueStart">
                <simpleCondition role="onSelection" key="BLUE" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body id="libBody">
        <!-- An import is not an include: this port never starts orange in the host (A.3.12 p.138, Conformance A.3.12/import). -->
        <port id="pOrange" component="orange" />
        <media id="orange" src="../shared/image-5.png" descriptor="descOrange" />
        <!-- A Referrer of purple inherits this src and descriptor, read in this document (A.3.12 p.139, Conformance A.3.12/import). -->
        <media id="purple" src="../shared/image-4.png" descriptor="descPurple" />
        <!-- A context Referrer of pair gets a copy of its port, media and link (A.3.12 p.139, Conformance A.3.12/reuse-copies). -->
        <context id="pair">
            <port id="pTeal" component="teal" />
            <media id="teal" src="../shared/image-6.png" descriptor="descTeal" />
            <media id="green" src="../shared/image-3.png" descriptor="descGreen" />
            <!-- teal's begin starts green (A.3.9 p.129 Table A.23). -->
            <link id="lTealBeginsGreen" xconnector="onBeginStart">
                <bind role="onBegin" component="teal" />
                <bind role="start" component="green" />
            </link>
        </context>
        <!-- An imported link never fires, not even on a Referrer's begin: purple's begin starts no orange (A.3.12 p.138, Conformance A.3.12/import). -->
        <link id="lPurpleBeginsOrange" xconnector="onBeginStart">
            <bind role="onBegin" component="purple" />
            <bind role="start" component="orange" />
        </link>
    </body>
</ncl>
