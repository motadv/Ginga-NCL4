-- On a set of go, posts a setPropertyValue of box's level that names document scope.
event.register(function(evt)
  if evt.type == 'attribution' and evt.name == 'go' and evt.action == 'start' then
    event.post({class='edit', command='setPropertyValue', scope='document', nodeId='box', propertyId='level', value=2})
  end
end)
