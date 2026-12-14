<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <ruleBase><rule id="isEn" var="lang" comparator="eq" value="en"/></ruleBase>
    <regionBase>
      <region id="rLeft" left="10%" width="20%"/>
      <region id="rRight" left="60%" width="20%"/>
    </regionBase>
    <descriptorBase>
      <descriptorSwitch id="dsw">
        <bindRule rule="isEn" constituent="dEn"/>
        <defaultDescriptor descriptor="dPt"/>
        <descriptor id="dEn" region="rLeft"/>
        <descriptor id="dPt" region="rRight"/>
      </descriptorSwitch>
    </descriptorBase>
  </head>
  <body id="main">
    <media id="settings" type="application/x-ginga-settings"><property name="lang" value="en"/></media>
    <media id="a" src="a.png" descriptor="dsw"/>
    <context id="inB">
      <media id="b" refer="a" instance="instSame"/>
    </context>
  </body>
</ncl>
