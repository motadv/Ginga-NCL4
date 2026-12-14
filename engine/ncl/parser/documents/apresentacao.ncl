<?xml version="1.0" encoding="ISO-8859-1"?>
<!-- <ncl id="videoLoopApp" xmlns="http://www.ginga.org/ncl/spec/NCL4.0/EDTVProfile"> -->
<ncl id="videoLoopApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="mainRegion" width="100%" height="100%" zIndex="1" />
        </regionBase>
        
        <descriptorBase>
            <descriptor id="descVideo" region="mainRegion" />
        </descriptorBase>
        
        <connectorBase>
            <causalConnector id="onEndStart">
                <simpleCondition role="onEnd" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    
    <body>
        <port id="pEntry" component="videoMain" />
        
        <media id="videoMain" src="media/sample-video.mp4" descriptor="descVideo" />
        
        <link xconnector="onEndStart">
            <bind role="onEnd" component="videoMain" />
            <bind role="start" component="videoMain" />
        </link>
    </body>
</ncl>