<?xml version="1.0" encoding="UTF-8"?>
<!-- The child body port "level" is the property the embedding media reaches; the child's own Link
     changes it, so the parent hears the change as an attribution on the media (A.3.6 p.118). -->
<ncl id="childProperty" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSet">
        <simpleCondition role="onBegin" />
        <simpleAction role="set" value="1" />
      </causalConnector>
    </connectorBase>
  </head>
  <body id="childBody">
    <port id="pTrigger" component="trigger" />
    <port id="pTarget" component="target" />
    <port id="level" component="target" interface="level" />
    <port id="tone" component="target" interface="tone" />
    <media id="trigger" src="trigger.png" />
    <media id="target" src="target.png">
      <property name="level" value="0" />
      <property name="tone" value="7" />
    </media>
    <link xconnector="onBeginSet">
      <bind role="onBegin" component="trigger" />
      <bind role="set" component="target" interface="level" />
    </link>
  </body>
</ncl>
