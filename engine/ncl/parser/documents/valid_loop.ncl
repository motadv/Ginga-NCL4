<?xml version="1.0" encoding="UTF-8"?>
<!--
  Valid MainDTV document: a single video that restarts when it ends.
  Demonstrates: regionBase, descriptorBase, connectorBase, media, link.
-->
<ncl id="videoLoopApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="fullscreen" width="100%" height="100%" zIndex="1"/>
    </regionBase>

    <descriptorBase>
      <descriptor id="descVideo" region="fullscreen"/>
    </descriptorBase>

    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>

  <body>
    <port id="entryPort" component="video"/>

    <media id="video" src="media/clip.mp4" descriptor="descVideo"/>

    <link xconnector="onEndStart">
      <bind role="onEnd" component="video"/>
      <bind role="start" component="video"/>
    </link>
  </body>
</ncl>
