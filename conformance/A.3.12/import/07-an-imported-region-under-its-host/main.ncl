<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="host" left="50%" width="50%" top="100" height="400"/>
      <importBase alias="l" documentURI="lib/layout.ncl" region="host"/>
    </regionBase>
    <descriptorBase><descriptor id="d" region="l#item"/></descriptorBase>
  </head>
  <body id="main">
    <media id="video" src="video.mp4" descriptor="d"/>
  </body>
</ncl>
