<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase><causalConnector id="onBegin_setFromX"><simpleCondition role="onBegin"/><simpleAction role="set" value="$x"/></causalConnector></connectorBase>
  </head>
  <body id="main">
    <media id="trig" type="video/mp4"/>
    <media id="target" type="video/mp4"><property name="level" value="0"/></media>
    <context id="menu">
      <port id="pInner" component="inner" interface="pLevel"/>
      <context id="inner">
        <port id="pLevel" component="src" interface="level"/>
        <media id="src" type="video/mp4"><property name="level" value="7"/></media>
      </context>
    </context>
    <switch id="pick">
      <switchPort id="spLevel"><mapping component="opt" interface="level"/></switchPort>
      <defaultComponent component="opt"/>
      <media id="opt" type="video/mp4"><property name="level" value="5"/></media>
    </switch>
    <link xconnector="onBegin_setFromX">
      <bind role="onBegin" component="trig"/>
      <bind role="set" component="target" interface="level"/>
      <bind role="x" component="pick" interface="spLevel"/>
    </link>
  </body>
</ncl>
