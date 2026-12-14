-- Raises an error under pcall on a set of score, and writes caught into heard.
event.register(function(evt)
  if evt.class == 'ncl' and evt.type == 'attribution' and evt.name == 'score' then
    if not pcall(error, 'no score') then
      event.post('out', {class='ncl', type='attribution', name='heard', action='start', value='caught'})
      event.post('out', {class='ncl', type='attribution', name='heard', action='stop'})
    end
  end
end)
