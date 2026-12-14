<?xml version="1.0" encoding="UTF-8"?>
<ncl id="nestedMasterEndsGrandchild" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dFirst" focusIndex="1" />
    </descriptorBase>
  </head>
  <body id="grandchildBody">
    <port id="pFirst" component="first" />
    <media id="settings" type="application/x-ginga-settings">
      <property name="application.currentFocus" />
      <property name="application.currentKeyMaster" />
    </media>
    <media id="first" src="first.png" descriptor="dFirst" />
  </body>
</ncl>
