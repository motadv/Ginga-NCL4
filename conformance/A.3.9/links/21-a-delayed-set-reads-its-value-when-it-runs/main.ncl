<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginCopyLater"><simpleCondition role="onBegin"/><simpleAction role="set" value="$origin" delay="2s"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="origin" src="o.png"><property name="level" value="1"/></media>
    <media id="target" src="t.png"><property name="level" value="0"/></media>
    <link xconnector="onBeginCopyLater"><bind role="onBegin" component="go"/><bind role="set" component="target" interface="level"/><bind role="origin" component="origin" interface="level"/></link>
  </body>
</ncl>
