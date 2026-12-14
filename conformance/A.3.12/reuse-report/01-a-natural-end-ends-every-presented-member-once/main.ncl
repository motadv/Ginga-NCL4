<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dShow" explicitDur="10s"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onAbortStart">
        <simpleCondition role="onAbort"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onPauseStart">
        <simpleCondition role="onPause"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onResumeStart">
        <simpleCondition role="onResume"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="show" src="show.mp4" descriptor="dShow"/>
      <media id="showEnd" src="card.png"/>
      <link xconnector="onEndStart">
        <bind role="onEnd" component="show"/>
        <bind role="start" component="showEnd"/>
      </link>
      <media id="showAbort" src="card.png"/>
      <link xconnector="onAbortStart">
        <bind role="onAbort" component="show"/>
        <bind role="start" component="showAbort"/>
      </link>
      <media id="showPause" src="card.png"/>
      <link xconnector="onPauseStart">
        <bind role="onPause" component="show"/>
        <bind role="start" component="showPause"/>
      </link>
      <media id="showResume" src="card.png"/>
      <link xconnector="onResumeStart">
        <bind role="onResume" component="show"/>
        <bind role="start" component="showResume"/>
      </link>
    <context id="inA">
      <media id="a" refer="show" instance="instSame"/>
      <media id="aEnd" src="card.png"/>
      <link xconnector="onEndStart">
        <bind role="onEnd" component="a"/>
        <bind role="start" component="aEnd"/>
      </link>
      <media id="aAbort" src="card.png"/>
      <link xconnector="onAbortStart">
        <bind role="onAbort" component="a"/>
        <bind role="start" component="aAbort"/>
      </link>
      <media id="aPause" src="card.png"/>
      <link xconnector="onPauseStart">
        <bind role="onPause" component="a"/>
        <bind role="start" component="aPause"/>
      </link>
      <media id="aResume" src="card.png"/>
      <link xconnector="onResumeStart">
        <bind role="onResume" component="a"/>
        <bind role="start" component="aResume"/>
      </link>
    </context>
    <context id="inB">
      <media id="b" refer="show" instance="instSame"/>
      <media id="bEnd" src="card.png"/>
      <link xconnector="onEndStart">
        <bind role="onEnd" component="b"/>
        <bind role="start" component="bEnd"/>
      </link>
      <media id="bAbort" src="card.png"/>
      <link xconnector="onAbortStart">
        <bind role="onAbort" component="b"/>
        <bind role="start" component="bAbort"/>
      </link>
      <media id="bPause" src="card.png"/>
      <link xconnector="onPauseStart">
        <bind role="onPause" component="b"/>
        <bind role="start" component="bPause"/>
      </link>
      <media id="bResume" src="card.png"/>
      <link xconnector="onResumeStart">
        <bind role="onResume" component="b"/>
        <bind role="start" component="bResume"/>
      </link>
    </context>
    <context id="gradA">
      <media id="ga" refer="show" instance="gradSame"/>
      <media id="gaEnd" src="card.png"/>
      <link xconnector="onEndStart">
        <bind role="onEnd" component="ga"/>
        <bind role="start" component="gaEnd"/>
      </link>
      <media id="gaAbort" src="card.png"/>
      <link xconnector="onAbortStart">
        <bind role="onAbort" component="ga"/>
        <bind role="start" component="gaAbort"/>
      </link>
      <media id="gaPause" src="card.png"/>
      <link xconnector="onPauseStart">
        <bind role="onPause" component="ga"/>
        <bind role="start" component="gaPause"/>
      </link>
      <media id="gaResume" src="card.png"/>
      <link xconnector="onResumeStart">
        <bind role="onResume" component="ga"/>
        <bind role="start" component="gaResume"/>
      </link>
    </context>
    <context id="gradB">
      <media id="gb" refer="show" instance="gradSame"/>
      <media id="gbEnd" src="card.png"/>
      <link xconnector="onEndStart">
        <bind role="onEnd" component="gb"/>
        <bind role="start" component="gbEnd"/>
      </link>
      <media id="gbAbort" src="card.png"/>
      <link xconnector="onAbortStart">
        <bind role="onAbort" component="gb"/>
        <bind role="start" component="gbAbort"/>
      </link>
      <media id="gbPause" src="card.png"/>
      <link xconnector="onPauseStart">
        <bind role="onPause" component="gb"/>
        <bind role="start" component="gbPause"/>
      </link>
      <media id="gbResume" src="card.png"/>
      <link xconnector="onResumeStart">
        <bind role="onResume" component="gb"/>
        <bind role="start" component="gbResume"/>
      </link>
    </context>
  </body>
</ncl>
