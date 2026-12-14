<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d1s" explicitDur="1s"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStartRepeating">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start" repeat="1" repeatDelay="4s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <context id="ctxResume">
      <port id="pResume" component="holderResume"/>
      <media id="holderResume" src="card.png"/>
      <media id="loopResume" src="card.png" descriptor="d1s"/>
      <link xconnector="onBeginStartRepeating">
        <bind role="onBegin" component="holderResume"/>
        <bind role="start" component="loopResume"/>
      </link>
    </context>
    <context id="ctxDerive">
      <port id="pDerive" component="holderDerive"/>
      <media id="holderDerive" src="card.png"/>
      <media id="loopDerive" src="card.png" descriptor="d1s"/>
      <link xconnector="onBeginStartRepeating">
        <bind role="onBegin" component="holderDerive"/>
        <bind role="start" component="loopDerive"/>
      </link>
    </context>
    <context id="ctxStop">
      <port id="pStop" component="holderStop"/>
      <media id="holderStop" src="card.png"/>
      <media id="loopStop" src="card.png" descriptor="d1s"/>
      <link xconnector="onBeginStartRepeating">
        <bind role="onBegin" component="holderStop"/>
        <bind role="start" component="loopStop"/>
      </link>
    </context>
    <context id="ctxAbort">
      <port id="pAbort" component="holderAbort"/>
      <media id="holderAbort" src="card.png"/>
      <media id="loopAbort" src="card.png" descriptor="d1s"/>
      <link xconnector="onBeginStartRepeating">
        <bind role="onBegin" component="holderAbort"/>
        <bind role="start" component="loopAbort"/>
      </link>
    </context>
  </body>
</ncl>
