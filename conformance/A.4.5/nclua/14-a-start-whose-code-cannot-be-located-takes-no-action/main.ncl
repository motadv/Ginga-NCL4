<?xml version="1.0" encoding="UTF-8"?>
<ncl id="ncluaNoSrc" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="p" component="lua"/>
    <media id="lua" src="scripts/missing.lua"/>
    <media id="began" src="a.png"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="lua"/><bind role="start" component="began"/></link>
  </body>
</ncl>
