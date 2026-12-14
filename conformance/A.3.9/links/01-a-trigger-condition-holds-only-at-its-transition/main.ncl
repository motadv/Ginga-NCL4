<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onRedStart"><simpleCondition role="onSelection" key="RED"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"><property name="level" value="0"/></media>
    <media id="began" src="card.png"/>
    <media id="red" src="card.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="v"/><bind role="start" component="began"/></link>
    <link xconnector="onRedStart"><bind role="onSelection" component="v"/><bind role="start" component="red"/></link>
  </body>
</ncl>
