<?xml version="1.0" encoding="UTF-8"?>
<ncl id="childKeys" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="inner" left="0%" top="0%" width="100%" height="100%" zIndex="1" /></regionBase>
    <descriptorBase>
      <descriptor id="dFirst" region="inner" focusIndex="1" moveRight="2" />
      <descriptor id="dSecond" region="inner" focusIndex="2" moveLeft="1" />
    </descriptorBase>
  </head>
  <body id="childBody">
    <port id="pFirst" component="first" />
    <port id="pSecond" component="second" />
    <media id="settings" type="application/x-ginga-settings">
      <property name="application.currentFocus" />
      <property name="application.currentKeyMaster" />
    </media>
    <media id="first" src="first.png" descriptor="dFirst" />
    <media id="second" src="second.png" descriptor="dSecond" />
  </body>
</ncl>
