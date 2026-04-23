CREATE OR REPLACE FUNCTION notify_order_status_update()
RETURNS TRIGGER AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status THEN
    PERFORM pg_notify(
      'order_status_updates',
      json_build_object(
        'order_id', NEW.id,
        'status', NEW.status,
        'changed_at', NOW()
      )::text
    );
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_order_status_update ON orders;

CREATE TRIGGER trg_order_status_update
AFTER UPDATE OF status ON orders
FOR EACH ROW
EXECUTE FUNCTION notify_order_status_update();