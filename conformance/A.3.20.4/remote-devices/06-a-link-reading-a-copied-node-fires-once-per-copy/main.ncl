<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase device="class_id"><region id="r" left="0" top="0" width="100%" height="100%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
    <connectorBase>
      <causalConnector id="reads">
        <compoundCondition operator="and">
          <simpleCondition role="onEnd"/>
          <assessmentStatement comparator="gte">
            <attributeAssessment role="readRight" eventType="attribution" attributeType="nodeProperty"/>
            <valueAssessment value="0"/>
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="set" value="$readRight"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="b">
    <media id="intro" src="intro.png"/>
    <media id="m" src="m.png" descriptor="d">
      <property name="left" value="0"/>
      <property name="right" value="0"/>
    </media>
    <link id="readsLink" xconnector="reads">
      <bind role="onEnd" component="intro"/>
      <bind role="readRight" component="m" interface="right"/>
      <bind role="set" component="m" interface="left"/>
    </link>
  </body>
</ncl>
