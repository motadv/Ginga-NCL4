<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d1s" explicitDur="1s"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStartTwice"><simpleCondition role="onBegin"/><simpleAction role="start" repeat="2"/></causalConnector>
      <causalConnector id="onBeginStartOnceMoreLater"><simpleCondition role="onBegin"/><simpleAction role="start" repeat="1" repeatDelay="0.5s"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="card.png"/>
    <media id="loop" src="card.png" descriptor="d1s"/>
    <link xconnector="onBeginStartTwice"><bind role="onBegin" component="go"/><bind role="start" component="loop"/></link>
    <media id="goStopped" src="card.png"/>
    <media id="stopped" src="card.png" descriptor="d1s"/>
    <link xconnector="onBeginStartTwice"><bind role="onBegin" component="goStopped"/><bind role="start" component="stopped"/></link>
    <media id="goAborted" src="card.png"/>
    <media id="aborted" src="card.png" descriptor="d1s"/>
    <link xconnector="onBeginStartTwice"><bind role="onBegin" component="goAborted"/><bind role="start" component="aborted"/></link>
    <media id="goLater" src="card.png"/>
    <media id="later" src="card.png" descriptor="d1s"/>
    <link xconnector="onBeginStartOnceMoreLater"><bind role="onBegin" component="goLater"/><bind role="start" component="later"/></link>
  </body>
</ncl>
