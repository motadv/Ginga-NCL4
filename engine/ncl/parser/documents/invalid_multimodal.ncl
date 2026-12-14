<ncl>
    <head>
        <regionBase>
            <region id="rgImg1" width="70%" height="50%" zIndex="1"/>
            <region id="rgImg2" height="50%" bottom="0px" zIndex="2"/>
        </regionBase>
    
        <descriptorBase>
            <descriptor id="descImg1" region="rgImg1"/>
            <descriptor id="descImg2" region="rgImg2"/>
        </descriptorBase>
      
        <connectorBase>
            
            <causalConnector id="onKeySelectionStart">
                <connectorParam name="key"/>
                <simpleCondition role="onSelection" key="$key"/>
                <simpleAction role="start"/>
            </causalConnector>

            <causalConnector id="onKeySelectionStop">
                <connectorParam name="key"/>
                <simpleCondition role="onSelection" key="$key"/>
                <simpleAction role="stop"/>
            </causalConnector>

            <causalConnector id="onHandPoseRecognitionStart">
                <connectorParam name="key"/>
                <simpleCondition role="onHandPoseRecognition" key="$key"/>
                <simpleAction role="start"/>
            </causalConnector>

            <causalConnector id="onHandPoseRecognitionStop">
                <connectorParam name="key"/>
                <simpleCondition role="onHandPoseRecognition" key="$key"/>
                <simpleAction role="stop"/>
            </causalConnector>
            
            <causalConnector id="onVoiceRecognitionStart">
                <connectorParam name="key"/>
                <simpleCondition role="onVoiceRecognition" key="$key"/>
                <simpleAction role="start"/>
            </causalConnector>

            <causalConnector id="onVoiceRecognitionStop">
                <connectorParam name="key"/>
                <simpleCondition role="onVoiceRecognition" key="$key"/>
                <simpleAction role="stop"/>
            </causalConnector>
            
        </connectorBase>

    </head>

    <body>

        <port id="pStart" component="img1"/>

        <media id="img1" src="img1.png" descriptor="descImg1"/>
        <media id="img2" src="img2.png" descriptor="descImg2"/>
        
        <link xconnector="onKeySelectionStart">
            <bind role="onSelection" component="img1">
                <bindParam name="key" value="1"/>
            </bind>
            <bind role="start" component="img2"/>
        </link>

        <link xconnector="onKeySelectionStop">
            <bind role="onSelection" component="img2">
                <bindParam name="key" value="2"/>
            </bind>
            <bind role="stop" component="img2"/>
        </link>

        <link xconnector="onHandPoseRecognitionStart">
            <bind role="onHandPoseRecognition" component="img1">
                <bindParam name="key" value="POINT"/>
            </bind>
            <bind role="start" component="img2"/>
        </link> 

        <link xconnector="onHandPoseRecognitionStop">
            <bind role="onHandPoseRecognition" component="img1">
                <bindParam name="key" value="OPEN"/>
            </bind>
            <bind role="stop" component="img2"/>
        </link>
        
        <link xconnector="onVoiceRecognitionStart">
            <bind role="onVoiceRecognition" component="img1">
                <bindParam name="key" value="iniciar"/>
            </bind>
            <bind role="start" component="img2"/>
        </link> 

        <link xconnector="onVoiceRecognitionStop">
            <bind role="onVoiceRecognition" component="img1">
                <bindParam name="key" value="parar"/>
            </bind>
            <bind role="stop" component="img2"/>
        </link> 
        
    </body>
</ncl>
    
