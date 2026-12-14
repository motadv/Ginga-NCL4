<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetRepeating">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="1" repeat="2" repeatDelay="2s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="mStop" src="card.png"><property name="p" value="0"/></media>
    <media id="mAbort" src="card.png"><property name="p" value="0"/></media>
    <link xconnector="onBeginSetRepeating">
      <bind role="onBegin" component="mStop"/>
      <bind role="set" component="mStop" interface="p"/>
    </link>
    <link xconnector="onBeginSetRepeating">
      <bind role="onBegin" component="mAbort"/>
      <bind role="set" component="mAbort" interface="p"/>
    </link>
  </body>
</ncl>
