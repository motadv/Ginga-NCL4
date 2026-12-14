<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <regionBase device="class_id"><region id="rRemote" left="0" top="0" width="100%" height="100%"/></regionBase>
    <regionBase><region id="rLocal" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase>
      <descriptorSwitch id="dsw">
        <bindRule rule="isEn" constituent="dRemote"/>
        <defaultDescriptor descriptor="dLocal"/>
        <descriptor id="dRemote" region="rRemote"/>
        <descriptor id="dLocal" region="rLocal"/>
      </descriptorSwitch>
    </descriptorBase>
  </head>
  <body id="b">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="en"/></media>
    <media id="m" src="m.png" descriptor="dsw"/>
  </body>
</ncl>
