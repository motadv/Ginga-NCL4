<?xml version="1.0" encoding="UTF-8"?>
<!--
  FAIL example: three distinct link validation errors.

  Error 1 — role not in connector (bind role="missingRole"):
    The connector "onBeginStart" declares only "onBegin" and "start".
    "missingRole" is not among them.

  Error 2 — component out of scope (bind component="clip"):
    "clip" is a direct child of the <inner> context, not of <body>.
    A body-level link may only bind direct children of <body>.

  Error 3 — undeclared connector param (linkParam name="badParam"):
    The connector declares only "delay". "badParam" is not a declared param.
-->
<ncl id="invalidLinkApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStart">
        <connectorParam name="delay"/>
        <simpleCondition role="onBegin"/>
        <simpleAction    role="start" delay="$delay"/>
      </causalConnector>
    </connectorBase>
  </head>

  <body>
    <media id="intro" src="media/intro.mp4"/>

    <context id="inner">
      <!-- clip lives inside <inner>, not directly under <body> -->
      <media id="clip" src="media/clip.mp4"/>
    </context>

    <link xconnector="onBeginStart">
      <!-- Error 3: "badParam" is not declared in the connector -->
      <linkParam name="badParam" value="oops"/>

      <!-- Error 1: "missingRole" is not declared in connector "onBeginStart" -->
      <bind role="missingRole" component="intro"/>

      <!-- Error 2: "clip" is a child of <inner>, not a direct child of <body> -->
      <bind role="start" component="clip"/>
    </link>
  </body>
</ncl>
