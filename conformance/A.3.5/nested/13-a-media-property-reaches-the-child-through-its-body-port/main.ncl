<?xml version="1.0" encoding="UTF-8"?>
<!-- A property the NCL media declares is the child body port it names, so the parent hears the
     child's attribution on that property (A.3.5 p.112, A.3.6 p.118, ADR nested-ncl-documents). -->
<ncl id="nestedProperty" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndAttributionStart">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops" />
        <simpleAction role="start" />
      </causalConnector>
      <causalConnector id="onBeginIfTone">
        <compoundCondition operator="and">
          <simpleCondition role="onBegin" />
          <assessmentStatement comparator="eq">
            <attributeAssessment role="tested" eventType="attribution" attributeType="nodeProperty" />
            <valueAssessment value="7" />
          </assessmentStatement>
        </compoundCondition>
        <simpleAction role="start" />
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="document" src="child.ncl">
      <property name="level" value="0" />
      <property name="tone" value="0" />
    </media>
    <media id="marker" src="marker.png" />
    <media id="go" src="go.png" />
    <media id="reader" src="reader.png" />
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="document" interface="level" />
      <bind role="start" component="marker" />
    </link>
    <link xconnector="onBeginIfTone">
      <bind role="onBegin" component="go" />
      <bind role="tested" component="document" interface="tone" />
      <bind role="start" component="reader" />
    </link>
  </body>
</ncl>
