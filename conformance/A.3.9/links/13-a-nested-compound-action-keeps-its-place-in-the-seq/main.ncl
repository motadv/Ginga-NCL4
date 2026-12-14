<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginNestedStartThenSet">
        <simpleCondition role="onBegin"/>
        <compoundAction operator="seq">
          <compoundAction operator="seq"><simpleAction role="start"/></compoundAction>
          <simpleAction role="set" value="2"/>
        </compoundAction>
      </causalConnector>
      <causalConnector id="onBeginSetOne"><simpleCondition role="onBegin"/><simpleAction role="set" value="1"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="t" src="card.png"/>
    <media id="holder" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginNestedStartThenSet"><bind role="onBegin" component="go"/><bind role="start" component="t"/><bind role="set" component="holder" interface="level"/></link>
    <link xconnector="onBeginSetOne"><bind role="onBegin" component="t"/><bind role="set" component="holder" interface="level"/></link>
  </body>
</ncl>
