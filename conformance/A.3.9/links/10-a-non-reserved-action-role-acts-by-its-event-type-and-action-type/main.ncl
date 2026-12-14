<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginShowAndMark">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq">
          <simpleAction role="show" eventType="presentation" actionType="start"/>
          <simpleAction role="mark" eventType="attribution" actionType="start" value="1"/>
        </compoundAction>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="t" src="card.png"/>
    <media id="holder" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginShowAndMark"><bind role="onBegin" component="go"/><bind role="show" component="t"/><bind role="mark" component="holder" interface="level"/></link>
  </body>
</ncl>
