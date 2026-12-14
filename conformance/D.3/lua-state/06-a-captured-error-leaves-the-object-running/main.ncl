<?xml version="1.0" encoding="UTF-8"?>
<ncl id="luaState" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onAbortStart"><simpleCondition role="onAbort"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body>
    <media id="lua" src="scripts/main.lua">
      <area id="menu" label="menu"/>
      <property name="score"/>
      <property name="heard"/>
    </media>
    <media id="box" src="box.png"><property name="level" value="1"/></media>
    <media id="aborted" src="aborted.png"/>
    <context id="ctx">
      <media id="same" refer="lua" instance="instSame"/>
    </context>
    <context id="ctx2">
      <media id="own" refer="lua" instance="new"/>
    </context>
    <link xconnector="onAbortStart"><bind role="onAbort" component="lua"/><bind role="start" component="aborted"/></link>
  </body>
</ncl>
