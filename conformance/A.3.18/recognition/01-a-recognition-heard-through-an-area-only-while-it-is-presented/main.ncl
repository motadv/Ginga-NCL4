<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onPoseStart"><simpleCondition role="onHandPoseRecognition"/><simpleAction role="start"/></causalConnector>
      <causalConnector id="onAreaEndStop"><simpleCondition role="onEnd"/><simpleAction role="stop"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"><area id="a" begin="2s" end="4s"/></media>
    <media id="areaHeard" src="card.png"/>
    <media id="mediaHeard" src="card.png"/>
    <link xconnector="onPoseStart"><bind role="onHandPoseRecognition" component="v" interface="a"/><bind role="start" component="areaHeard"/></link>
    <link xconnector="onPoseStart"><bind role="onHandPoseRecognition" component="v"/><bind role="start" component="mediaHeard"/></link>
    <link xconnector="onAreaEndStop"><bind role="onEnd" component="v" interface="a"/><bind role="stop" component="areaHeard"/></link>
  </body>
</ncl>
