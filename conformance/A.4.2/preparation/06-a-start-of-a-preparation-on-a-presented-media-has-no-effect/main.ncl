<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartPreparation"><simpleCondition role="onBegin"/><simpleAction role="startPreparation"/></causalConnector>
      <causalConnector id="onBeginPreparationRestart"><simpleCondition role="onBeginPreparation"/><compoundAction operator="seq"><simpleAction role="stop"/><simpleAction role="start"/></compoundAction></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="card.png"/>
    <media id="v" src="v.mp4"/>
    <media id="prepBegan" src="card.png"/>
    <link xconnector="onBeginStartPreparation"><bind role="onBegin" component="go"/><bind role="startPreparation" component="v"/></link>
    <link xconnector="onBeginPreparationRestart"><bind role="onBeginPreparation" component="v"/><bind role="stop" component="prepBegan"/><bind role="start" component="prepBegan"/></link>
  </body>
</ncl>
