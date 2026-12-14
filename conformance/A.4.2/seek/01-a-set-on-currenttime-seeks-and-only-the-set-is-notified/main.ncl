<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d20s" explicitDur="20s"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onEndAttributionStart"><simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4" descriptor="d20s"><property name="currentTime"/></media>
    <media id="seeked" src="card.png"/>
    <link xconnector="onEndAttributionStart"><bind role="onEndAttribution" component="v" interface="currentTime"/><bind role="start" component="seeked"/></link>
  </body>
</ncl>
