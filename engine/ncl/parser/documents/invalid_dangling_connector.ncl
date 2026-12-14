<?xml version="1.0" encoding="UTF-8"?>
<!--
  FAIL example: link references connector "onBeginStop" which was never declared.
  Result: unresolved cross-reference error (Walk 2).
-->
<ncl id="danglingConnApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>

  <body>
    <media id="video" src="media/clip.mp4"/>

    <link xconnector="onBeginStop">
      <bind role="onBegin" component="video"/>
      <bind role="stop"    component="video"/>
    </link>
  </body>
</ncl>
