<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetThenCopy">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq">
          <simpleAction role="assign" eventType="attribution" actionType="start" value="5"/>
          <simpleAction role="set" value="$from"/>
        </compoundAction>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="trig" src="t.png"/>
    <media id="a" type="video/mp4"><property name="x" value="1"/></media>
    <media id="b" type="video/mp4"><property name="y" value="0"/></media>
    <link xconnector="onBeginSetThenCopy">
      <bind role="onBegin" component="trig"/>
      <bind role="assign" component="a" interface="x"/>
      <bind role="set" component="b" interface="y"/>
      <bind role="from" component="a" interface="x"/>
    </link>
  </body>
</ncl>
