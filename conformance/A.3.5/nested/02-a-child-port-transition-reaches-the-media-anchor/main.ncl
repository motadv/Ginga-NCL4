<?xml version="1.0" encoding="UTF-8"?>
<!-- A child port's transition is the embedding media's area anchor transition, so the parent's Links
     hear it (A.3.5 p.112, ADR nested-ncl-documents). -->
<ncl id="nestedAnchor" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="screen" left="0%" top="0%" width="100%" height="100%" zIndex="1" />
    </regionBase>
    <descriptorBase>
      <descriptor id="media" region="screen" />
    </descriptorBase>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin" />
        <simpleAction role="start" />
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="document" src="child.ncl" descriptor="media">
      <area id="aChild" label="pChild" />
    </media>
    <media id="marker" src="marker.png" descriptor="media" />
    <link id="lChildBeginsMarker" xconnector="onBeginStart">
      <bind role="onBegin" component="document" interface="aChild" />
      <bind role="start" component="marker" />
    </link>
  </body>
</ncl>
