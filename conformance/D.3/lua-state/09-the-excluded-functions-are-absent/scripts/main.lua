-- Writes into heard the excluded names it can still reach, or none.
local reached = {}
for name, f in pairs({loadlib = package.loadlib, clock = os.clock, execute = os.execute, exit = os.exit, getenv = os.getenv,
    remove = os.remove, rename = os.rename, tmpname = os.tmpname, setlocale = os.setlocale, debug = debug, io = io}) do
  if f ~= nil then reached[#reached + 1] = name end
end
table.sort(reached)
event.register(function(evt)
  if evt.class == 'ncl' and evt.type == 'presentation' and evt.action == 'start' then
    event.post('out', {class='ncl', type='attribution', name='heard', action='start', value=#reached == 0 and 'none' or table.concat(reached, ' ')})
    event.post('out', {class='ncl', type='attribution', name='heard', action='stop'})
  end
end)
