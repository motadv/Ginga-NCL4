<?xml version="1.0" encoding="UTF-8"?>
<ncl id="editResultIds" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/><simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="show">
    <port id="pCtx" component="ctx"/>
    <context id="ctx">
      <port id="pIn" component="inner"/>
      <media id="inner" src="inner.png"/>
    </context>
  </body>
</ncl>
