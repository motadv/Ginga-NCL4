<?xml version="1.0" encoding="UTF-8"?>
<!--
  PASS example: exercises the three context-sensitive link checks.
  1. Role check:      bind roles ("onBegin", "start") are declared in the connector.
  2. Component scope: body-level link binds only direct children of <body> (intro, outro).
  3. Param name:      linkParam "delay" is declared as a <connectorParam> in the connector.
  Additionally, the inner context has its own link that correctly binds its own child (clip).
-->
<ncl id="validLinkApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="fullscreen" width="100%" height="100%" zIndex="1"/>
    </regionBase>

    <descriptorBase>
      <descriptor id="desc" region="fullscreen"/>
    </descriptorBase>

    <connectorBase>
      <!--
        Connector declares two roles (onBegin, start) and one param (delay).
        All bind role values and linkParam names below must come from this list.
      -->
      <causalConnector id="onBeginStart">
        <connectorParam name="delay"/>
        <simpleCondition role="onBegin"/>
        <simpleAction    role="start" delay="$delay"/>
      </causalConnector>
    </connectorBase>
  </head>

  <body>
    <!-- Direct children of <body> — valid bind component targets for body-level links -->
    <media id="intro"  src="media/intro.mp4"  descriptor="desc"/>
    <media id="outro"  src="media/outro.mp4"  descriptor="desc"/>

    <!-- inner is also a direct child of <body>, so it is a valid bind target too -->
    <context id="inner">
      <!-- clip is a direct child of <inner> — only valid as a bind target for links inside <inner> -->
      <media id="clip" src="media/clip.mp4" descriptor="desc"/>

      <!-- Context-level link: binds clip, which is a direct child of <inner>. VALID. -->
      <link xconnector="onBeginStart">
        <linkParam name="delay" value="0s"/>
        <bind role="onBegin" component="clip"/>
        <bind role="start"   component="clip"/>
      </link>
    </context>

    <!--
      Body-level link: binds intro and outro, both direct children of <body>. VALID.
      linkParam "delay" is declared in the connector. VALID.
    -->
    <link xconnector="onBeginStart">
      <linkParam name="delay" value="2s"/>
      <bind role="onBegin" component="intro"/>
      <bind role="start"   component="outro"/>
    </link>
  </body>
</ncl>
