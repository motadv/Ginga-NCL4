<?xml version="1.0" encoding="UTF-8"?>
<!-- The child's own Link hears the reported end of trigger and stops green, whose port is the
     embedding media's area (A.3.5 p.112, A.3.9 p.129). -->
<ncl id="childLink" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="inner" left="0%" top="0%" width="100%" height="100%" zIndex="1" /></regionBase>
    <descriptorBase><descriptor id="media" region="inner" /></descriptorBase>
    <connectorBase>
      <causalConnector id="onEndStop">
        <simpleCondition role="onEnd" />
        <simpleAction role="stop" />
      </causalConnector>
    </connectorBase>
  </head>
  <body id="childBody">
    <port id="pTrigger" component="trigger" />
    <port id="pChild" component="green" />
    <media id="trigger" src="trigger.png" descriptor="media" />
    <media id="green" src="green.png" descriptor="media" />
    <link id="lTriggerEndsGreen" xconnector="onEndStop">
      <bind role="onEnd" component="trigger" />
      <bind role="stop" component="green" />
    </link>
  </body>
</ncl>
