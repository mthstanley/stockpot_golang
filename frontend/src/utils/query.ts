export const getQueryInt = (
  searchParams: URLSearchParams,
  key: string,
  def: number,
) => {
  const rawValue = searchParams.get(key);
  const value = rawValue ? parseInt(rawValue, 10) : def;
  return isNaN(value) ? def : value;
};
