<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSet"><simpleCondition role="onBegin"/><simpleAction role="set" value="1"/></causalConnector>
      <causalConnector id="onEndAttributionStart"><simpleCondition role="onEndAttribution"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="t" src="card.png"/>
    <media id="holder" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginSet"><bind role="onBegin" component="go"/><bind role="set" component="holder" interface="level"/></link>
    <link xconnector="onEndAttributionStart"><bind role="onEndAttribution" component="holder" interface="level"/><bind role="start" component="t"/></link>
  </body>
</ncl>
