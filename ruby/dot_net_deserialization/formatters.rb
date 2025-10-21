module MS
module NRBF
module DotNetDeserialization
module Formatters

require_relative 'formatters/binary_formatter'
require_relative 'formatters/los_formatter'
require_relative 'formatters/json_net_formatter'
require_relative 'formatters/soap_formatter'

NAMES = [
  :BinaryFormatter,
  :JsonNetFormatter,
  :LosFormatter,
  :SoapFormatter
]

end
end
end
end
