<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
    <connectorBase>
      <causalConnector id="onAbortStart">
        <simpleCondition role="onAbort"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="b">
    <media id="m" src="m.png" descriptor="d"/>
    <media id="marker" src="marker.png"/>
    <link id="lAbort" xconnector="onAbortStart">
      <bind role="onAbort" component="m"/>
      <bind role="start" component="marker"/>
    </link>
  </body>
</ncl>
