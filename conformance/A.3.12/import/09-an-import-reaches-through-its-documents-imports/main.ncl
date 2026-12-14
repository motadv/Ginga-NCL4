<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase><importBase alias="c" documentURI="sub/middle.ncl"/></connectorBase>
  </head>
  <body id="main">
    <media id="video" src="video.mp4"/>
    <media id="banner" src="banner.png"/>
    <link xconnector="c#onBeginStart">
      <bind role="onBegin" component="video"/>
      <bind role="start" component="banner"/>
    </link>
  </body>
</ncl>
