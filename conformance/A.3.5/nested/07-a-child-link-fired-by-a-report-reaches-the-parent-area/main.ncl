<?xml version="1.0" encoding="UTF-8"?>
<!-- The child's port end reaches the embedding media's area aChild, so the parent's Link hears it
     and starts marker in the same Reaction (A.3.5 p.112, A.3.9 p.129). -->
<ncl id="nestedLink" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="screen" left="0%" top="0%" width="100%" height="100%" zIndex="1" /></regionBase>
    <descriptorBase><descriptor id="media" region="screen" /></descriptorBase>
    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd" />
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
    <link id="lChildEndsMarker" xconnector="onEndStart">
      <bind role="onEnd" component="document" interface="aChild" />
      <bind role="start" component="marker" />
    </link>
  </body>
</ncl>
