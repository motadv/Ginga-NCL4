<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="half" width="50%">
        <region id="inner"/>
      </region>
    </regionBase>
    <descriptorBase>
      <descriptor id="inHalf" region="inner"/>
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginSlideOver2s">
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="300px" duration="2s"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="go.png"/>
    <media id="box" src="box.png" descriptor="inHalf"><property name="left" value="10%"/></media>
    <link xconnector="onBeginSlideOver2s"><bind role="onBegin" component="go"/><bind role="set" component="box" interface="left"/></link>
  </body>
</ncl>
