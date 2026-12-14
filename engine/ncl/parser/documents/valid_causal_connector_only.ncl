<?xml version="1.0" encoding="UTF-8"?>
<!--
  Valid CausalConnectorProfile document.
  Contains only elements from modules included in CausalConnectorProfile:
  Structure (ncl, head), ConnectorBase (connectorBase),
  CausalConnectorFunctionality (causalConnector, simpleCondition, simpleAction).
  The profile uses no <body> (A.3.1 p.97).
  Expected: correct profile resolved, zero module-level profile warnings.
-->
<ncl id="connectorOnlyApp" xmlns="http://www.ncl.org.br/NCL4.0/CausalConnectorProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndStart">
        <simpleCondition role="onEnd"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
</ncl>
