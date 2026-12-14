<?xml version="1.0" encoding="UTF-8"?>
<!--
  FAIL example: multiple independent errors in one document, showing that the validator
  accumulates all errors in a single pass instead of stopping at the first.

  Errors present:
    1. region "r1" uses invalid dimension "50px"
    2. descriptor "d1" references region "noSuchRegion" (dangling ref)
    3. media "vid" references descriptor "noSuchDescriptor" (dangling ref)
    4. link references connector "noSuchConnector" (dangling ref)
    5. bind component "noSuchMedia" is not a known media or context id

  Warning present:
    1. Unknown NCL profile "UnknownProfile"
-->
<ncl id="multiErrorApp" xmlns="http://www.ncl.org.br/NCL4.0/UnknownProfile">
  <head>
    <regionBase>
      <region id="r1" width="50px" height="100%" zIndex="1"/>
    </regionBase>

    <descriptorBase>
      <descriptor id="d1" region="noSuchRegion"/>
    </descriptorBase>

    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>

  <body>
    <media id="vid" src="media/clip.mp4" descriptor="noSuchDescriptor"/>

    <link xconnector="noSuchConnector">
      <bind role="onEnd" component="noSuchMedia"/>
      <bind role="start" component="vid"/>
    </link>
  </body>
</ncl>
