-- When a link starts one of its areas, the script edits the running presentation by edit events, which
-- the Engine applies to the presentation only (ABNT NBR 25608 D.5.6 p.386, A.3.22.2 pp.174-175 Table A.38,
-- ADR editing).
local edits = {
    -- extra starts green only through the link the script adds, so green's start shows both edits applied.
    add = function()
        event.post('out', {class = 'edit', command = 'addNode', xmlNode = '<media id="green" src="shared/image-3.png" descriptor="descGreen"/>', URIList = {'shared/image-3.png'}})
        event.post('out', {class = 'edit', command = 'addLink', xmlLink = '<link id="lLuaEditorExtraBeginsGreen" xconnector="onBeginStart"><bind role="onBegin" component="luaEditor" interface="extra"/><bind role="start" component="green"/></link>'})
        event.post('out', {class = 'ncl', type = 'presentation', label = 'extra', action = 'start'})
    end,
    remove = function()
        event.post('out', {class = 'edit', command = 'removeNode', nodeId = 'green'})
    end,
    move = function()
        event.post('out', {class = 'edit', command = 'setPropertyValue', nodeId = 'red', propertyId = 'left', value = '76%'})
    end,
}

event.register(function(evt)
    if evt.type == 'presentation' and evt.action == 'start' and edits[evt.label] then
        edits[evt.label]()
    end
end, 'ncl')
