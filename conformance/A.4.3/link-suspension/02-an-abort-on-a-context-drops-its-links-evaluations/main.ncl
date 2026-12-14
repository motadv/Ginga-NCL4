<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetLater"><simpleCondition role="onBegin"/><simpleAction role="set" value="1" delay="2s"/></causalConnector>
      <causalConnector id="onEndSet"><simpleCondition role="onEnd"/><simpleAction role="set" value="1"/></causalConnector>
      <causalConnector id="onAbortSet"><simpleCondition role="onAbort"/><simpleAction role="set" value="1"/></causalConnector>
      <causalConnector id="onPauseSet"><simpleCondition role="onPause"/><simpleAction role="set" value="1"/></causalConnector>
      <causalConnector id="onAllBeginSet"><simpleCondition role="onBegin" max="unbounded" qualifier="and"/><simpleAction role="set" value="1"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <context id="scene">
      <property name="later" value="0"/>
      <property name="aborted" value="0"/>
      <property name="both" value="0"/>
      <media id="a" src="a.mp4"/>
      <media id="b" src="b.mp4"/>
      <link xconnector="onBeginSetLater"><bind role="onBegin" component="a"/><bind role="set" component="scene" interface="later"/></link>
      <link xconnector="onAbortSet"><bind role="onAbort" component="a"/><bind role="set" component="scene" interface="aborted"/></link>
      <link xconnector="onAllBeginSet"><bind role="onBegin" component="a"/><bind role="onBegin" component="b"/><bind role="set" component="scene" interface="both"/></link>
    </context>
  </body>
</ncl>
