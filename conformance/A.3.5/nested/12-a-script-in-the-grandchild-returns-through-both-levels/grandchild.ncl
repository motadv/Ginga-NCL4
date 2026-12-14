<?xml version="1.0" encoding="UTF-8"?>
<ncl id="nestedDeepChainGrandchild" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dLua" focusIndex="1" />
    </descriptorBase>
  </head>
  <body id="grandchildBody">
    <port id="pLua" component="lua" />
    <media id="settings" type="application/x-ginga-settings">
      <property name="application.currentFocus" />
      <property name="application.currentKeyMaster" />
    </media>
    <media id="lua" src="scripts/main.lua" descriptor="dLua">
      <property name="heard" />
    </media>
  </body>
</ncl>
