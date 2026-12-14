<?xml version="1.0" encoding="UTF-8"?>
<ncl id="ncluaSettings" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSet">
        <connectorParam name="value"/>
        <simpleCondition role="onBegin"/><simpleAction role="set" value="$value"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="p" component="lua"/>
    <media id="settings" type="application/x-ginga-settings">
      <property name="user.greeting" value="hi"/>
    </media>
    <media id="lua" src="scripts/main.lua">
      <property name="seen"/>
    </media>
    <link xconnector="onBeginSet">
      <bind role="onBegin" component="lua"/>
      <bind role="set" component="settings" interface="user.greeting"><bindParam name="value" value="hello"/></bind>
    </link>
  </body>
</ncl>
