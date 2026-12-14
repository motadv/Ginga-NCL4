<?xml version="1.0" encoding="UTF-8"?>
<!-- Key control Feature bundle: key control passes to a selected NCLua object, which hears every key as a
     D.5.3 key event, and returns to the Engine on BACK, which moves Focus to application.currentFocus; a link
     setting application.currentKeyMaster also moves it. BACK with the Engine holding control fires the links
     keyed on it (A.3.13 pp.140-141, A.3.5 Table A.19, A.3.18 Table A.29; ABNT NBR 25608 D.5.3 p.385;
     ADR per-node-topics). Every record the script posts out is on {doc}/luaKeys/posts (ADR nclua). -->
<ncl id="e2eKeyMaster" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="leftRegion" left="5%" top="10%" width="40%" height="40%" zIndex="1" />
            <region id="rightRegion" left="55%" top="10%" width="40%" height="40%" zIndex="1" />
            <region id="bottomRegion" left="30%" top="55%" width="40%" height="40%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <!-- luaKeys has the lowest focusIndex, so it takes the first Focus (A.3.13 p.140). -->
            <descriptor id="descLuaKeys" focusBorderColor="white" region="leftRegion" focusIndex="1" moveRight="2" />
            <descriptor id="descBlue" focusBorderColor="white" region="rightRegion" focusIndex="2" moveLeft="1" />
            <descriptor id="descRed" region="bottomRegion" />
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onRedSet">
                <connectorParam name="value" type="string" />
                <simpleCondition role="onSelection" key="RED" />
                <simpleAction role="set" value="$value" />
            </causalConnector>
            <causalConnector id="onBackStart">
                <simpleCondition role="onSelection" key="BACK" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pLuaKeys" component="luaKeys" />
        <port id="pBlue" component="blue" />
        <!-- currentFocus follows Focus onto luaKeys, so BACK returns Focus there (A.3.5 p.114, A.3.13 p.141). -->
        <media id="settings" type="application/x-ginga-settings">
            <property name="application.currentFocus" />
            <property name="application.currentKeyMaster" />
        </media>
        <!-- luaKeys draws nothing; it posts back every key it hears (D.5.3 p.385, ADR nclua). -->
        <media id="luaKeys" src="scripts/keys.lua" descriptor="descLuaKeys" />
        <media id="blue" src="shared/image-2.png" descriptor="descBlue" />
        <media id="red" src="shared/image-1.png" descriptor="descRed" />

        <!-- RED, with the Engine holding control, sets currentKeyMaster to luaKeys and hands it control
             (A.3.13 p.141, A.3.18 Table A.29). -->
        <link id="lKeyRedGivesLuaKeysControl" xconnector="onRedSet">
            <linkParam name="value" value="luaKeys" />
            <bind role="onSelection" component="blue" />
            <bind role="set" component="settings" interface="application.currentKeyMaster" />
        </link>

        <!-- BACK with the Engine holding control selects the presented media, so this link starts red; BACK
             to a script holding control only returns control (A.3.13 p.141, A.3.18 Table A.29). -->
        <link id="lKeyBackStartsRed" xconnector="onBackStart">
            <bind role="onSelection" component="blue" />
            <bind role="start" component="red" />
        </link>
    </body>
</ncl>
