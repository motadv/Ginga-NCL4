<?xml version="1.0" encoding="UTF-8"?>
<ncl id="nestedMasterEndsChild" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dInner" focusIndex="1" />
    </descriptorBase>
  </head>
  <body id="childBody">
    <port id="pInner" component="inner" />
    <media id="settings" type="application/x-ginga-settings">
      <property name="application.currentFocus" />
      <property name="application.currentKeyMaster" />
    </media>
    <media id="inner" src="grandchild.ncl" descriptor="dInner" />
  </body>
</ncl>
