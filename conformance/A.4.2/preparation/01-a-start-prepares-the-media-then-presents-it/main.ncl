<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginPreparationStart"><simpleCondition role="onBeginPreparation"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onEndPreparationStart"><simpleCondition role="onEndPreparation"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"/>
    <media id="prepBegan" src="card.png"/>
    <media id="prepEnded" src="card.png"/>
    <link xconnector="onBeginPreparationStart"><bind role="onBeginPreparation" component="v"/><bind role="start" component="prepBegan"/></link>
    <link xconnector="onEndPreparationStart"><bind role="onEndPreparation" component="v"/><bind role="start" component="prepEnded"/></link>
  </body>
</ncl>
