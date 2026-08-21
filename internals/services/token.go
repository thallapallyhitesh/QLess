package services

import (
	"QueueLess/internals/models"
	"errors"

	
)

func (s *Services) CreateToken(queueid int64) (*models.Tokens, error){

	queue,err:=s.repo.GetQueueByID(queueid)
	if err!=nil{
		return nil,err
	}

	if queue.Status==models.QueueClosed{
		return nil,errors.New("Queue is paused")
	}

	lastest,err:=s.repo.GetLatestTokenNumber(queueid)
	if err!=nil{
		return nil,err
	}
	token:=&models.Tokens{
		QueueID:int(queueid),
		TokenNumber:lastest+1,
		Status:models.TokenWaiting,
	}
	err=s.repo.CreateToken(token)

	return token,err
}


func (s *Services) ServeNextToken(queueid int64) error{
	queue,err:=s.repo.GetQueueByID(queueid)
	if err!=nil{
		return err
	}
	if queue.Status==models.QueueClosed{
		return errors.New("Queue is paused")
	}

	current:=queue.CurrentToken+1

	return s.repo.UpdateCurrentToken(queueid,current)
	
}

func (s *Services) DeleteToken(id int64) error {

	return s.repo.DeleteToken(id)
}

func (s *Services) GetTokenStatus(queueid int64, tokenNumber int) (*models.Tokens,error){

	return s.repo.GetTokenByNumber(queueid, tokenNumber)
}
	