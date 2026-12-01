package client

import "github.com/bishopfox/sliver/protobuf/clientpb"

func (c *Client) BeaconTasks(beaconID string) ([]*clientpb.BeaconTask, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	resp, err := c.rpc.GetBeaconTasks(ctx, &clientpb.Beacon{ID: beaconID})
	if err != nil {
		return nil, err
	}
	return resp.GetTasks(), nil
}

func (c *Client) BeaconTaskContent(taskID string) (*clientpb.BeaconTask, error) {
	ctx, cancel := c.ctx()
	defer cancel()
	return c.rpc.GetBeaconTaskContent(ctx, &clientpb.BeaconTask{ID: taskID})
}

func (c *Client) RmBeacon(beaconID string) error {
	ctx, cancel := c.ctx()
	defer cancel()
	_, err := c.rpc.RmBeacon(ctx, &clientpb.Beacon{ID: beaconID})
	return err
}
