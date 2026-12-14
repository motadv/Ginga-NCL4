<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isA" var="which" comparator="eq" value="a"/></ruleBase>
    <regionBase device="class_a"><region id="rA" left="0" top="0" width="100%" height="100%"/></regionBase>
    <regionBase device="class_b"><region id="rB" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase>
      <descriptorSwitch id="dsw">
        <bindRule rule="isA" constituent="dA"/>
        <defaultDescriptor descriptor="dB"/>
        <descriptor id="dA" region="rA"/>
        <descriptor id="dB" region="rB"/>
      </descriptorSwitch>
    </descriptorBase>
  </head>
  <body id="b">
    <media id="settings" type="application/x-ginga-settings"><property name="which" value="a"/></media>
    <media id="m" src="m.png" descriptor="dsw"/>
  </body>
</ncl>
