<ncl id="editing" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile"><head><connectorBase>
 <causalConnector id="begin"><simpleCondition role="onBegin"/><simpleAction role="start" max="unbounded" qualifier="seq"/></causalConnector>
</connectorBase></head><body>
 <port id="pIntro" component="intro"/><media id="intro" src="intro.png"/>
 <media id="a" src="a.png"/><media id="b" src="b.png"/>
 <link id="kept" xconnector="begin"><bind role="onBegin" component="intro"/><bind role="start" component="a"/><bind role="start" component="b"/></link>
</body></ncl>
