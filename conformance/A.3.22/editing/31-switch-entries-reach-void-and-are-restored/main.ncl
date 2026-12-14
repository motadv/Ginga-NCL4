<ncl id="editing" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head>
 <ruleBase><rule id="yes" var="lang" comparator="eq" value="pt"/></ruleBase>
 <connectorBase><causalConnector id="begin"><simpleCondition role="onBegin"/><simpleAction role="start"/></causalConnector></connectorBase>
</head><body>
 <port id="entry" component="sw" interface="sp"/>
 <media id="settings" type="application/x-ginga-settings"><property name="lang" value="pt"/></media>
 <media id="marker" src="marker.png"/>
 <switch id="sw">
  <switchPort id="sp"><mapping component="ad"/><mapping component="other"/></switchPort>
  <bindRule constituent="ad" rule="yes"/><bindRule constituent="other" rule="yes"/>
  <defaultComponent component="ad"/>
  <media id="ad" src="ad.png"/><media id="other" src="other.png"/>
 </switch>
 <link id="shown" xconnector="begin"><bind role="onBegin" component="sw" interface="sp"/><bind role="start" component="marker"/></link>
</body></ncl>
