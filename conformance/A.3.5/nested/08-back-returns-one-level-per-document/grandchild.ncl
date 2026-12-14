<?xml version="1.0" encoding="UTF-8"?>
<ncl id="nestedKeyChainGrandchild" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dFirst" focusIndex="1" moveRight="2" />
      <descriptor id="dSecond" focusIndex="2" moveLeft="1" />
    </descriptorBase>
  </head>
  <body id="grandchildBody">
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
