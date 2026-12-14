<?xml version="1.0" encoding="UTF-8"?>
<ncl id="lifetimes" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetLater">
        <connectorParam name="value"/>
        <simpleCondition role="onBegin"/><simpleAction role="set" value="$value" delay="2s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body>
    <port id="pP" component="p"/>
    <media id="settings" type="application/x-ginga-settings"><property name="application.virtualKeyboardLayout" value="standard"/></media>
    <media id="p" src="p.png"/>
    <media id="m" src="m.png"><property name="explicitDur" value="1s"/></media>
    <link xconnector="onBeginSetLater">
      <bind role="onBegin" component="m"/>
      <bind role="set" component="settings" interface="application.virtualKeyboardLayout"><bindParam name="value" value="numeric"/></bind>
    </link>
  </body>
</ncl>
