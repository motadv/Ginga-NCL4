<?xml version="1.0" encoding="UTF-8"?>
<!-- Text Feature bundle: a text/plain and a text/html media drawn with the Text properties fontFamily, fontSize,
     fontStyle, fontVariant, fontWeight and fontColor, their style sheet and their background (A.3.7 pp.121-123
     Table A.21); fontFamily names a face of the document's <fontBase> (A.3.7 p.123). Where the norm gives no
     default the Engine's are sent (ADR per-node-topics). A set restyles a text while it plays (A.3.9 p.132). -->
<ncl id="e2eText" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <!-- A face no Player ships, loaded from the bundle (A.3.7 p.123). -->
        <fontBase>
            <font fontFamily="Bundle Serif" src="shared/serif-bold.ttf" />
        </fontBase>
        <regionBase>
            <region id="plainRegion" left="2%" top="10%" width="46%" height="40%" zIndex="1" />
            <region id="pageRegion" left="52%" top="10%" width="46%" height="40%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <!-- style is the locator of a style sheet (A.3.7 p.121 Table A.21). -->
            <descriptor id="descPlain" region="plainRegion">
                <descriptorParam name="style" value="text/plain.css" />
            </descriptor>
            <descriptor id="descPage" region="pageRegion">
                <descriptorParam name="style" value="text/page.css" />
            </descriptor>
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onRedSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="RED" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="onGreenSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="GREEN" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pPlain" component="plain" />
        <port id="pPage" component="page" />
        <media id="plain" src="text/plain.txt" descriptor="descPlain">
            <property name="fontFamily" value="Bundle Serif, serif" />
            <property name="fontSize" value="48px" />
            <property name="fontStyle" value="italic" />
            <property name="fontVariant" value="small-caps" />
            <property name="fontColor" value="yellow" />
            <property name="background" value="navy" />
        </media>
        <!-- No fontColor: the Engine's default, black (ADR per-node-topics). -->
        <media id="page" src="text/page.html" descriptor="descPage">
            <property name="fontColor" />
        </media>
        <!-- A set on a Text property restyles the media while it occurs (A.3.9 p.132). -->
        <link id="lRedPlainRed" xconnector="onRedSet">
            <bind role="onSelection" component="plain" />
            <bind role="set" component="plain" interface="fontColor">
                <bindParam name="value" value="red" />
            </bind>
        </link>
        <link id="lGreenPageLime" xconnector="onGreenSet">
            <bind role="onSelection" component="page" />
            <bind role="set" component="page" interface="fontColor">
                <bindParam name="value" value="lime" />
            </bind>
        </link>
    </body>
</ncl>
