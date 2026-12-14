<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSet">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="0.5"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pSettings" component="settings"/>
    <port id="pLua" component="lua"/>
    <media id="settings" type="application/x-ginga-settings">
      <property name="transparency" value="0"/>
    </media>
    <media id="lua" src="app.lua"/>
    <link xconnector="onBeginSet">
      <bind role="onBegin" component="settings"/>
      <bind role="set" component="settings" interface="transparency"/>
    </link>
  </body>
</ncl>
