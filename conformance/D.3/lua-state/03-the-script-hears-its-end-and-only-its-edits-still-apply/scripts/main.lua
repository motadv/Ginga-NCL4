-- On its stop, posts heard and a setPropertyValue of box's level.
event.register(function(evt)
  if evt.class == 'ncl' and evt.type == 'presentation' and evt.label == '' and evt.action == 'stop' then
    event.post('out', {class='ncl', type='attribution', name='heard', action='start', value='ended'})
    event.post('out', {class='edit', command='setPropertyValue', nodeId='box', propertyId='level', value='2'})
  end
end)
