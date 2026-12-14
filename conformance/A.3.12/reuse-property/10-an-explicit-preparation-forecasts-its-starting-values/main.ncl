<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="topSecondRegion" left="26.5%" top="10%" width="22.5%" height="38%" zIndex="1"/>
    </regionBase>
    <descriptorBase>
      <descriptor id="descBlue" region="topSecondRegion"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStartPreparation"><simpleCondition role="onBegin"/><simpleAction role="startPreparation"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pGo" component="go"/>
    <media id="go" src="go.png"/>
    <media id="blue" src="blue.png" descriptor="descBlue">
      <property name="top" value="20%"/>
    </media>
    <context id="blueAgain">
      <port id="pReusedBlue" component="reusedBlue"/>
      <media id="reusedBlue" refer="blue" instance="instSame">
        <property name="top" value="55%"/>
        <property name="left" value="51%"/>
      </media>
    </context>
    <link xconnector="onBeginStartPreparation"><bind role="onBegin" component="go"/><bind role="startPreparation" component="blueAgain" interface="pReusedBlue"/></link>
  </body>
</ncl>
