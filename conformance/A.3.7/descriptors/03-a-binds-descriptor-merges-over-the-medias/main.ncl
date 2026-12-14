<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="rOwn" left="10%" top="10%" width="20%" height="20%"/>
      <region id="rBind" left="50%" top="60%" width="20%" height="20%"/>
    </regionBase>
    <descriptorBase>
      <descriptor id="dOwn" region="rOwn"><descriptorParam name="soundLevel" value="0.25"/></descriptor>
      <descriptor id="dBind" region="rBind"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStart"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="go.png"/>
    <media id="v" src="v.mp4" descriptor="dOwn"/>
    <link xconnector="onBeginStart"><bind role="onBegin" component="go"/><bind role="start" component="v" descriptor="dBind"/></link>
  </body>
</ncl>
