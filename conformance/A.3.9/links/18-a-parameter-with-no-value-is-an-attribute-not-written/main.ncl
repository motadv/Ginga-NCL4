<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartAfter">
        <connectorParam name="d"/>
        <simpleCondition role="onBegin"/>
        <simpleAction role="start" delay="$d"/>
      </causalConnector>
      <causalConnector id="onBeginSetTo">
        <connectorParam name="v"/>
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="$v"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="t" src="card.png"/>
    <media id="holder" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginStartAfter"><bind role="onBegin" component="go"/><bind role="start" component="t"/></link>
    <link xconnector="onBeginSetTo"><bind role="onBegin" component="go"/><bind role="set" component="holder" interface="level"/></link>
  </body>
</ncl>
