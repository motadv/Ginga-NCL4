-- Writes settings.user.greeting into its seen property on its start.
event.register(function(evt)
  if evt.action == 'start' and evt.label == '' and evt.type ~= 'attribution' then
    event.post('out', {class='ncl', type='attribution', action='start', name='seen', value=settings.user.greeting})
  end
end)
