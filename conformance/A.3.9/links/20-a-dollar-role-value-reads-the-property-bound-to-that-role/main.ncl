<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetFromOrigin">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="$origin"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="go.png"/>
    <media id="source" type="video/mp4"><property name="level" value="7"/></media>
    <media id="target" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginSetFromOrigin">
      <bind role="onBegin" component="go"/>
      <bind role="set" component="target" interface="level"/>
      <bind role="origin" component="source" interface="level"/>
    </link>
  </body>
</ncl>
