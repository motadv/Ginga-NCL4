<ncl id="void" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
 <head><connectorBase>
  <causalConnector id="check">
   <compoundCondition operator="and"><simpleCondition role="onBegin"/>
    <compoundStatement operator="and" isNegated="true"><assessmentStatement comparator="eq"><attributeAssessment role="read" eventType="presentation" attributeType="state"/><valueAssessment value="sleeping"/></assessmentStatement></compoundStatement>
   </compoundCondition><simpleAction role="start"/>
  </causalConnector>
 </connectorBase></head>
 <body><port id="p" component="x"/>
  <media id="x" src="x.png"/><media id="a" src="a.png"/>
  <switch id="empty"><switchPort id="sp"><mapping component="missing" interface="p"/></switchPort><defaultComponent component="missing"/></switch>
  <link xconnector="check"><bind role="onBegin" component="x"/><bind role="read" component="empty" interface="sp"/><bind role="start" component="a"/></link>
 </body>
</ncl>
