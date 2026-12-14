<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onResumeStart"><simpleCondition role="onResume"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <context id="scene">
      <media id="a" src="a.mp4"/>
      <media id="b" src="card.png"/>
      <link xconnector="onResumeStart"><bind role="onResume" component="a"/><bind role="start" component="b"/></link>
    </context>
  </body>
</ncl>
