<?xml version="1.0" encoding="UTF-8"?>
<ncl id="menu" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="rIcon" left="5%" top="5%" width="10%" height="10%"/></regionBase>
    <descriptorBase><descriptor id="d1" region="rIcon"/></descriptorBase>
    <ruleBase><rule id="rEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <simpleCondition role="onBegin"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="menuBody">
    <port id="pIcon" component="icon"/>
    <media id="icon" src="img/icon.png" descriptor="d1"/>
    <media id="label" src="label.txt"/>
    <link xconnector="onBeginStart">
      <bind role="onBegin" component="icon"/>
      <bind role="start" component="label"/>
    </link>
    <context id="panel">
      <port id="pButton" component="button"/>
      <media id="button" src="button.png" descriptor="d1"/>
      <media id="hint" src="hint.txt"/>
      <link xconnector="onBeginStart">
        <bind role="onBegin" component="button"/>
        <bind role="start" component="hint"/>
      </link>
    </context>
    <switch id="pick">
      <bindRule rule="rEn" constituent="en"/>
      <defaultComponent component="pt"/>
      <media id="en" src="en.png"/>
      <media id="pt" src="pt.png"/>
    </switch>
  </body>
</ncl>
