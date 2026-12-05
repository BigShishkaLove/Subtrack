import React, { useEffect, useState } from "react";

export function Logo({ item, catalog, small = false }) {
  const c = catalog.find((c) => c.id === (item.service || item.id)),
    [bad, setBad] = useState(false);
  useEffect(() => setBad(false), [c?.logo]);
  return (
    <span
      className={"svc-logo " + (small ? "small" : "")}
      style={{ "--svc": c?.color || "#436be5" }}
    >
      {c?.logo && !bad ? (
        <img src={c.logo} alt="" onError={() => setBad(true)} />
      ) : (
        item.name.slice(0, 1)
      )}
    </span>
  );
}
