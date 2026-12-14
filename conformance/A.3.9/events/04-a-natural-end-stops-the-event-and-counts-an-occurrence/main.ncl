<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d2s" explicitDur="2s"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onEndStart"><simpleCondition role="onEnd"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onAbortStart"><simpleCondition role="onAbort"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="timed" src="card.png" descriptor="d2s"/>
    <media id="timedEnded" src="card.png"/>
    <media id="timedAborted" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="timed"/><bind role="start" component="timedEnded"/></link>
    <link xconnector="onAbortStart"><bind role="onAbort" component="timed"/><bind role="start" component="timedAborted"/></link>
    <media id="v" src="v.mp4"/>
    <media id="vEnded" src="card.png"/>
    <media id="vAborted" src="card.png"/>
    <link xconnector="onEndStart"><bind role="onEnd" component="v"/><bind role="start" component="vEnded"/></link>
    <link xconnector="onAbortStart"><bind role="onAbort" component="v"/><bind role="start" component="vAborted"/></link>
  </body>
</ncl>
