<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onPoseStart"><simpleCondition role="onHandPoseRecognition"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="v" src="v.mp4"><area id="tile" left="0" top="0" width="10" height="10"/></media>
    <media id="areaHeard" src="card.png"/>
    <media id="mediaHeard" src="card.png"/>
    <link xconnector="onPoseStart"><bind role="onHandPoseRecognition" component="v" interface="tile"/><bind role="start" component="areaHeard"/></link>
    <link xconnector="onPoseStart"><bind role="onHandPoseRecognition" component="v"/><bind role="start" component="mediaHeard"/></link>
  </body>
</ncl>
