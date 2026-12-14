<?xml version="1.0" encoding="UTF-8"?>
<!-- Editing commands Feature bundle: a DTV service changes the running document by an editing command
     on the document's edit topic (A.3.22.2 pp.167-175, Table A.38; ADR editing). setPropertyValue sets a
     <property> as a set does (Table A.38 p.175), at once or postponed by its time (ABNT NBR 25608 D.5.6
     p.387), and a command the Engine does not apply is answered ignored with its reason. stopDocument,
     startDocument, pauseDocument and resumeDocument act on the body (Table A.38 p.171), and a restart
     presents the kept document, which only a document-scoped edit revises (D.5.6 p.386; ADR editing).
     addNode, removeNode, addLink and removeLink splice into the running document (Table A.38 p.174, ADR editing).
     An NCLua object edits the presentation too, by an edit event (D.5.6 p.386; ADR editing). -->
<ncl id="e2eEdit" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="topFirstRegion" left="2%" top="10%" width="22.5%" height="38%" zIndex="1" />
            <region id="topLastRegion" left="76%" top="10%" width="22%" height="38%" zIndex="1" />
            <!-- Where an added node shows; no media of the document uses it (ADR editing). -->
            <region id="bottomMiddleRegion" left="38%" top="55%" width="24%" height="38%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descRed" region="topFirstRegion" />
            <descriptor id="descBlue" region="topLastRegion" />
            <!-- An added node names it, so it shows apart from red and blue (ADR editing). -->
            <descriptor id="descGreen" region="bottomMiddleRegion" />
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onEndAttributionStart">
                <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops" />
                <simpleAction role="start" />
            </causalConnector>
            <!-- Only the link luaEditor adds uses it (ADR editing). -->
            <causalConnector id="onBeginStart">
                <simpleCondition role="onBegin" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="on1Start">
                <simpleCondition role="onSelection" key="1" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="on2Start">
                <simpleCondition role="onSelection" key="2" />
                <simpleAction role="start" />
            </causalConnector>
            <causalConnector id="on3Start">
                <simpleCondition role="onSelection" key="3" />
                <simpleAction role="start" />
            </causalConnector>
            <!-- Only an added link uses it: GREEN on a Presented media starts the bound one (A.3.9 p.127, A.3.13 p.141). -->
            <causalConnector id="onGreenSelectionStart">
                <simpleCondition role="onSelection" key="GREEN" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pRed" component="red" />
        <port id="pLuaEditor" component="luaEditor" />
        <!-- red is the media the edits set, Presented from the start. setPropertyValue names a <property>
             the node declares, its value still from the region (Table A.38 p.175, A.3.6 p.119). -->
        <media id="red" src="shared/image-1.png" descriptor="descRed">
            <property name="left" />
            <property name="top" />
        </media>
        <!-- blue starts only through lRedTopSetStartsBlue. -->
        <media id="blue" src="shared/image-2.png" descriptor="descBlue" />
        <!-- luaEditor edits the presentation when a link starts one of its areas, named by label (A.4.5 p.187,
             D.5.6 p.386). It has no region, so it draws nothing, and the key links are bound to it, Presented
             from the start, so removing red voids none of them (A.3.18 Table A.29). -->
        <media id="luaEditor" src="scripts/editor.lua">
            <area id="add" label="add" />
            <area id="extra" label="extra" />
            <area id="remove" label="remove" />
            <area id="move" label="move" />
        </media>

        <!-- An edit's attribution is Commanded and goes through the reaction, so links on it fire (ADR editing). -->
        <link id="lRedTopSetStartsBlue" xconnector="onEndAttributionStart">
            <bind role="onEndAttribution" component="red" interface="top" />
            <bind role="start" component="blue" />
        </link>

        <!-- 1 makes luaEditor add green and a link from its extra area to it, then start extra (D.5.6 p.386). -->
        <link id="lKey1StartsLuaEditorAdd" xconnector="on1Start">
            <bind role="onSelection" component="luaEditor" />
            <bind role="start" component="luaEditor" interface="add" />
        </link>
        <!-- 2 makes luaEditor remove green (D.5.6 p.386, Table A.38 p.174). -->
        <link id="lKey2StartsLuaEditorRemove" xconnector="on2Start">
            <bind role="onSelection" component="luaEditor" />
            <bind role="start" component="luaEditor" interface="remove" />
        </link>
        <!-- 3 makes luaEditor set red's left to 76%, an edit of the presentation only (D.5.6 p.386, Table A.38 p.175). -->
        <link id="lKey3StartsLuaEditorMove" xconnector="on3Start">
            <bind role="onSelection" component="luaEditor" />
            <bind role="start" component="luaEditor" interface="move" />
        </link>
    </body>
</ncl>
