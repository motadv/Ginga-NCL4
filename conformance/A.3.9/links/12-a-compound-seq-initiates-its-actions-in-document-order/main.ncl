<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartThenSet">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq"><simpleAction role="start"/><simpleAction role="set" value="2"/></compoundAction>
      </causalConnector>
      <causalConnector id="onBeginSetThenStart">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq"><simpleAction role="set" value="2"/><simpleAction role="start"/></compoundAction>
      </causalConnector>
      <causalConnector id="onBeginSetOne"><simpleCondition role="onBegin"/><simpleAction role="set" value="1"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="startFirst" src="card.png"/>
    <media id="setFirst" src="card.png"/>
    <media id="holderA" type="video/mp4"><property name="level" value="0"/></media>
    <media id="holderB" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginSetThenStart"><bind role="onBegin" component="go"/><bind role="start" component="setFirst"/><bind role="set" component="holderB" interface="level"/></link>
    <link xconnector="onBeginStartThenSet"><bind role="onBegin" component="go"/><bind role="set" component="holderA" interface="level"/><bind role="start" component="startFirst"/></link>
    <link xconnector="onBeginSetOne"><bind role="onBegin" component="startFirst"/><bind role="set" component="holderA" interface="level"/></link>
    <link xconnector="onBeginSetOne"><bind role="onBegin" component="setFirst"/><bind role="set" component="holderB" interface="level"/></link>
  </body>
</ncl>
