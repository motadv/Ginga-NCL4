<?xml version="1.0" encoding="UTF-8"?>
<ncl id="removeInterface" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onAbortStart">
        <simpleCondition role="onAbort"/><simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="pClip" component="clip"/>
    <media id="clip" src="clip.mp4"><area id="part" begin="1s" end="10s"/></media>
    <media id="note" src="note.png"/>
    <link id="lPart" xconnector="onAbortStart"><bind role="onAbort" component="clip" interface="part"/><bind role="start" component="note"/></link>
  </body>
</ncl>
